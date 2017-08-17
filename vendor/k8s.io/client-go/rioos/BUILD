package(default_visibility = ["//visibility:public"])

licenses(["notice"])

load(
    "@io_bazel_rules_go//go:def.bzl",
    "go_library",
)

go_library(
    name = "go_default_library",
    srcs = [
        "clientset.go",
        "doc.go",
    ],
    tags = ["automanaged"],
    deps = [
        "//vendor/github.com/golang/glog:go_default_library",
        "//vendor/k8s.io/client-go/discovery:go_default_library",
        "//vendor/k8s.io/client-go/rioos/typed/admissionregistration/v1alpha1:go_default_library",
        "//vendor/k8s.io/client-go/rioos/typed/apps/v1beta1:go_default_library",
        "//vendor/k8s.io/client-go/rioos/typed/authentication/v1:go_default_library",
        "//vendor/k8s.io/client-go/rioos/typed/authentication/v1beta1:go_default_library",
        "//vendor/k8s.io/client-go/rioos/typed/authorization/v1:go_default_library",
        "//vendor/k8s.io/client-go/rioos/typed/authorization/v1beta1:go_default_library",
        "//vendor/k8s.io/client-go/rioos/typed/autoscaling/v1:go_default_library",
        "//vendor/k8s.io/client-go/rioos/typed/autoscaling/v2alpha1:go_default_library",
        "//vendor/k8s.io/client-go/rioos/typed/batch/v1:go_default_library",
        "//vendor/k8s.io/client-go/rioos/typed/batch/v2alpha1:go_default_library",
        "//vendor/k8s.io/client-go/rioos/typed/certificates/v1beta1:go_default_library",
        "//vendor/k8s.io/client-go/rioos/typed/core/v1:go_default_library",
        "//vendor/k8s.io/client-go/rioos/typed/extensions/v1beta1:go_default_library",
        "//vendor/k8s.io/client-go/rioos/typed/networking/v1:go_default_library",
        "//vendor/k8s.io/client-go/rioos/typed/policy/v1beta1:go_default_library",
        "//vendor/k8s.io/client-go/rioos/typed/rbac/v1alpha1:go_default_library",
        "//vendor/k8s.io/client-go/rioos/typed/rbac/v1beta1:go_default_library",
        "//vendor/k8s.io/client-go/rioos/typed/settings/v1alpha1:go_default_library",
        "//vendor/k8s.io/client-go/rioos/typed/storage/v1:go_default_library",
        "//vendor/k8s.io/client-go/rioos/typed/storage/v1beta1:go_default_library",
        "//vendor/k8s.io/client-go/rest:go_default_library",
        "//vendor/k8s.io/client-go/util/flowcontrol:go_default_library",
    ],
)
