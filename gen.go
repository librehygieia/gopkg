package gopkg

import (
	_ "connectrpc.com/connect/v2"
	_ "google.golang.org/protobuf/proto"
)

//go:generate buf generate proto --template buf.gen.yaml
