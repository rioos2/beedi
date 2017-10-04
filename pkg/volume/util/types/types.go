/* Copyright (c) 2017 RioCorp Inc. */

// Package types defines types used only by volume components
package types

import "k8s.io/apimachinery/pkg/types"

// UniquePodName defines the type to key pods off of
type UniquePodName types.UID
