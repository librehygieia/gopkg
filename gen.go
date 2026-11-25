package gopkg

import (
	_ "connectrpc.com/connect/v2"
	_ "github.com/srikrsna/protoc-gen-gotag/tagger"
	_ "google.golang.org/protobuf/proto"
)

//go:generate buf generate proto --template buf.gen.yaml
//go:generate buf generate proto --template buf.gen.tag.yaml
