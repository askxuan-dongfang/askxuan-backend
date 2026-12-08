package provider

import "testing"

func TestPrivateBucketSurvivesOlderReleasePolicy(t *testing.T) {
	p := &MinIOProvider{bucket: "media"}
	for _, key := range []string{"incoming/private/fixture", "private/1/version"} {
		if p.bucketFor(key) != "media-private" {
			t.Fatal(key)
		}
	}
	for _, key := range []string{"incoming/shared/fixture", "shared/2/version", "image/2026/legacy.jpg"} {
		if p.bucketFor(key) != "media" {
			t.Fatal(key)
		}
	}
}
