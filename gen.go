package gopkg

import (
	_ "connectrpc.com/connect"
	_ "google.golang.org/protobuf/proto"
)

//go:generate buf generate proto --template buf.gen.yaml
