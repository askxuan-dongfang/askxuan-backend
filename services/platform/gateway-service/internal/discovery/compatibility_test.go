package discovery

import (
	"context"
	"net"
	"testing"
	"time"

	pb "go.etcd.io/etcd/api/v3/etcdserverpb"
	clientv3 "go.etcd.io/etcd/client/v3"
	"google.golang.org/grpc"
)

type deployedMaintenance struct {
	pb.UnimplementedMaintenanceServer
}

func (deployedMaintenance) Status(context.Context, *pb.StatusRequest) (*pb.StatusResponse, error) {
	return &pb.StatusResponse{Version: "3.5.15"}, nil
}

func TestRPCClientSupportsDeployedEtcd(t *testing.T) {
	// go-zero checks the cluster version on startup. The Compose cluster still runs 3.5.15.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	pb.RegisterMaintenanceServer(server, &deployedMaintenance{})
	go server.Serve(listener)
	t.Cleanup(server.Stop)

	client, err := clientv3.New(clientv3.Config{
		Endpoints:        []string{listener.Addr().String()},
		DialTimeout:      5 * time.Second,
		RejectOldCluster: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })
}
