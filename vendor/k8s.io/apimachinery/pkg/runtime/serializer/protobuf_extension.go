// Copyright (c) 2017 RioCorp Inc.

package serializer

import (
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/serializer/protobuf"
)

const (
	// contentTypeProtobuf is the protobuf type exposed for Kubernetes. It is private to prevent others from
	// depending on it unintentionally.
	// TODO: potentially move to pkg/api (since it's part of the Kube public API) and pass it in to the
	//   CodecFactory on initialization.
	contentTypeProtobuf = "application/vnd.kubernetes.protobuf"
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
	//serializerExtensions = append(serializerExtensions)
}
