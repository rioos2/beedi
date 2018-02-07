// Copyright (c) 2018 Rio Advancement Inc.

package serializer

import (
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/serializer/protobuf"
)

const (
	// contentTypeProtobuf is the protobuf type exposed for Rioos. It is private to prevent others from
	// depending on it unintentionally.
	// TODO: potentially move to pkg/api (since it's part of the Rio public API) and pass it in to the
	//   CodecFactory on initialization.
	contentTypeProtobuf = "application/vnd.rioos.protobuf"
)

func protobufSerializer(scheme *runtime.Scheme) (serializerType, bool) {
	serializer := protobuf.NewSerializer(scheme, scheme, contentTypeProtobuf)
	raw := protobuf.NewRawSerializer(scheme, scheme, contentTypeProtobuf)
	return serializerType{
		AcceptContentTypes: []string{contentTypeProtobuf},
		ContentType:        contentTypeProtobuf,
		FileExtensions:     []string{"pb"},
		Serializer:         serializer,

		Framer:           protobuf.LengthDelimitedFramer,
		StreamSerializer: raw,
	}, true
}

func init() {
	serializerExtensions = append(serializerExtensions, protobufSerializer)
}
