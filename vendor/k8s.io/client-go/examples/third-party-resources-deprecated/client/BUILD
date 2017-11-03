package(default_visibility = ["//visibility:public"])

licenses(["notice"])

load(
    "@io_bazel_rules_go//go:def.bzl",
    "go_library",
)

go_library(
    name = "go_default_library",
    srcs = [
        "client.go",
        "tpr.go",
    ],
    tags = ["automanaged"],
    deps = [
        "//vendor/gitlab.com/rioos/beedi/pkg/apis/core/v1:go_default_library",
        "//vendor/gitlab.com/rioos/beedi/pkg/apis/extensions/v1beta1:go_default_library",
        "//vendor/k8s.io/apimachinery/pkg/api/errors:go_default_library",
        "//vendor/k8s.io/apimachinery/pkg/apis/meta/v1:go_default_library",
        "//vendor/k8s.io/apimachinery/pkg/runtime:go_default_library",
        "//vendor/k8s.io/apimachinery/pkg/runtime/serializer:go_default_library",
        "//vendor/k8s.io/apimachinery/pkg/util/wait:go_default_library",
        "//vendor/k8s.io/client-go/examples/third-party-resources-deprecated/apis/tpr/v1:go_default_library",
        "//vendor/gitlab.com/rioos/beedi/pkg/client/clientset:go_default_library",
        "//vendor/k8s.io/client-go/rest:go_default_library",
    ],
)
