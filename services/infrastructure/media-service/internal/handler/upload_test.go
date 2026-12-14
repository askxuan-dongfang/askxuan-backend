package handler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/askxuan/common"
	"github.com/askxuan/media-service/internal/logic"
	"github.com/askxuan/media-service/internal/model"
	"github.com/askxuan/media-service/internal/provider"
	"github.com/askxuan/media-service/internal/svc"
	"github.com/askxuan/media-service/internal/types"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

type mediaRows struct {
	model.MediaModel
	rows map[int64]model.Media
}

func (db *mediaRows) Insert(_ context.Context, m *model.Media) (*model.Media, error) {
	m.Id = int64(len(db.rows) + 1)
	m.Status = "uploading"
	db.rows[m.Id] = *m
	return m, nil
}
func (db *mediaRows) FindOne(_ context.Context, id int64) (*model.Media, error) {
	m, ok := db.rows[id]
	if !ok {
		return nil, errors.New("missing")
	}
	return &m, nil
}
func (db *mediaRows) Complete(ctx context.Context, id int64, owner, key, playback, cover string, coverID, size int64, mime string) (*model.Media, error) {
	m, e := db.FindOne(ctx, id)
	if e != nil || m.OwnerId != owner {
		panic("bad fixture owner")
	}
	m.Status = "ready"
	m.ObjectName = key
	m.PlaybackUrl = playback
	db.rows[id] = *m
	return m, nil
}

type fixtureFile struct{ *bytes.Reader }

func (fixtureFile) Close() error { return nil }

type fileData struct {
	data       []byte
	mime, etag string
}
type objectStore map[string]fileData

func (objectStore) Name() string { return "memory" }
func (o objectStore) Put(_ context.Context, k string, r io.Reader, n int64, mime string) error {
	v, e := io.ReadAll(r)
	if e != nil {
		return e
	}
	h := sha256.Sum256(v)
	o[k] = fileData{v, mime, hex.EncodeToString(h[:])}
	return nil
}
func (o objectStore) Open(_ context.Context, k, etag string) (io.ReadSeekCloser, error) {
	v, ok := o[k]
	if !ok || (etag != "" && v.etag != etag) {
		return nil, errors.New("missing object version")
	}
	return fixtureFile{bytes.NewReader(v.data)}, nil
}
func (o objectStore) Stat(_ context.Context, k string) (provider.ObjectInfo, error) {
	v, ok := o[k]
	if !ok {
		return provider.ObjectInfo{}, errors.New("missing")
	}
	return provider.ObjectInfo{Size: int64(len(v.data)), ContentType: v.mime, ETag: v.etag}, nil
}
func (o objectStore) Copy(_ context.Context, k, dst, etag string) error {
	if o[k].etag != etag {
		return errors.New("version changed")
	}
	o[dst] = o[k]
	return nil
}
func (o objectStore) Remove(_ context.Context, k string) error { delete(o, k); return nil }

func TestPrivateUploadAndSharedPublication(t *testing.T) {
	const secret = "private-media-fixture-for-handler-test"
	s := &svc.ServiceContext{MediaModel: &mediaRows{rows: map[int64]model.Media{}}, MediaProvider: objectStore{}}
	s.Config.Auth.AccessSecret = secret
	var c rest.RestConf
	if e := conf.FillDefault(&c); e != nil {
		t.Fatal(e)
	}
	c.Name = "media-test"
	server, e := rest.NewServer(c)
	if e != nil {
		t.Fatal(e)
	}
	defer server.Stop()
	RegisterHandlers(server, s)
	req := func(method, path, token, mime string, body []byte) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, bytes.NewReader(body))
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		if mime != "" {
			r.Header.Set("Content-Type", mime)
		}
		w := httptest.NewRecorder()
		server.ServeHTTP(w, r)
		return w
	}
	token := func(kind, role string) string {
		v, e := common.GenAccessToken(secret, common.TokenInfo{UserId: 7, UserType: kind, Roles: []string{role}}, 60)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	customer, staff := token("user", "customer"), token("admin", "master")
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 1, 1)), nil); err != nil {
		t.Fatal(err)
	}
	photo := encoded.Bytes()
	upload := func(auth string, body []byte) (types.UploadCredentialResp, *httptest.ResponseRecorder) {
		w := req("POST", "/api/v1/media/uploads/credentials", auth, "application/json", []byte(fmt.Sprintf(`{"fileName":"photo.jpg","mediaType":"image","contentType":"image/jpeg","fileSize":%d}`, len(body))))
		var grant struct {
			Code int
			Data types.UploadCredentialResp
		}
		if json.Unmarshal(w.Body.Bytes(), &grant) != nil || grant.Code != 0 || grant.Data.MediaId == 0 {
			t.Fatal(w.Body.String())
		}
		w = req("PUT", grant.Data.UploadUrl, "", "image/jpeg", body)
		if w.Code != 204 {
			t.Fatalf("upload status %d", w.Code)
		}
		return grant.Data, req("POST", "/api/v1/media/"+strconv.FormatInt(grant.Data.MediaId, 10)+"/complete", auth, "application/json", []byte("{}"))
	}
	read := func(w *httptest.ResponseRecorder) types.Media {
		var v struct {
			Code int
			Data types.Media
		}
		if json.Unmarshal(w.Body.Bytes(), &v) != nil || v.Code != 0 || v.Data.PlaybackUrl == "" {
			t.Fatal(w.Body.String())
		}
		return v.Data
	}
	g, w := upload(customer, photo)
	m := read(w)
	if w = req("GET", m.PlaybackUrl, "", "", nil); !bytes.Equal(w.Body.Bytes(), photo) {
		t.Fatalf("private read %d", w.Code)
	}
	sameNumber := req("GET", "/api/v1/media/"+strconv.FormatInt(m.Id, 10), staff, "", nil)
	if strings.Contains(sameNumber.Body.String(), "playbackUrl") {
		t.Fatal("staff received customer link")
	}
	u, _ := url.Parse(m.PlaybackUrl)
	if w = req("GET", u.Path, "", "", nil); w.Code != 404 {
		t.Fatal("unsigned read accepted")
	}
	if w = req("PUT", g.UploadUrl, "", "image/jpeg", photo); w.Code == 204 {
		t.Fatal("completed object still writable")
	}
	_, w = upload(customer, []byte("plain text"))
	var result struct{ Code int }
	if json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Code == 0 {
		t.Fatal("declared JPEG with text bytes was promoted")
	}
	_, w = upload(staff, photo)
	shared := read(w)
	if !strings.Contains(shared.PlaybackUrl, "/shared/") || !bytes.Equal(req("GET", shared.PlaybackUrl, "", "", nil).Body.Bytes(), photo) {
		t.Fatal("publisher cannot share validated media")
	}
}

type checkedReader struct {
	io.ReadSeekCloser
	closed bool
}

func (r *checkedReader) Close() error {
	r.closed = true
	return r.ReadSeekCloser.Close()
}

type uploadStore struct {
	objectStore
	reader *checkedReader
}

func (s *uploadStore) Open(ctx context.Context, key, etag string) (io.ReadSeekCloser, error) {
	obj, err := s.objectStore.Open(ctx, key, etag)
	if err != nil {
		return nil, err
	}
	s.reader = &checkedReader{ReadSeekCloser: obj}
	return s.reader, nil
}

func (s *uploadStore) Remove(ctx context.Context, key string) error {
	// MinIO cannot take the delete lock while a partially read GET is open.
	if !s.reader.closed {
		return errors.New("upload is still being read")
	}
	return s.objectStore.Remove(ctx, key)
}

func TestCompleteReleasesInspectionReaderBeforeDeletingStagingObject(t *testing.T) {
	var picture bytes.Buffer
	if err := png.Encode(&picture, image.NewRGBA(image.Rect(0, 0, 20, 20))); err != nil {
		t.Fatal(err)
	}
	picture.Write(make([]byte, 580032-picture.Len()))
	for _, valid := range []bool{true, false} {
		const key = "incoming/private/test"
		body := append([]byte(nil), picture.Bytes()...)
		if !valid {
			body[0] = 0
		}
		store := &uploadStore{objectStore: objectStore{key: {data: body, mime: "image/png", etag: "v1"}}}
		db := &mediaRows{rows: map[int64]model.Media{1: {Id: 1, Status: "uploading", OwnerId: "7", ObjectName: key, FileSize: int64(len(body)), MediaType: "image", ContentType: "image/png"}}}
		s := &svc.ServiceContext{MediaModel: db, MediaProvider: store}
		req := &types.UploadCompleteReq{Id: 1, UserId: "7"}
		asset, err := logic.CompleteUpload(context.Background(), s, req, "user")
		if store.reader == nil || !store.reader.closed {
			t.Fatal("inspection reader leaked")
		}
		_, staged := store.objectStore[key]
		if !valid {
			if err == nil || !staged || db.rows[1].Status != "uploading" {
				t.Fatal("invalid image was promoted")
			}
			continue
		}
		if err != nil || asset == nil || asset.Status != "ready" || staged {
			t.Fatalf("status=%s staging retained=%t error=%v", db.rows[1].Status, staged, err)
		}
		if !bytes.Equal(store.objectStore["private/1/v1"].data, body) {
			t.Fatal("sealed bytes changed")
		}
		again, err := logic.CompleteUpload(context.Background(), s, req, "user")
		if err != nil || again.Id != asset.Id || len(store.objectStore) != 1 {
			t.Fatal("duplicate confirmation not idempotent")
		}
	}
}
