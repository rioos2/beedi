/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package errors

import "fmt"

var CorruptCheckpointError = fmt.Errorf("checkpoint is corrupted.")
var CheckpointNotFoundError = fmt.Errorf("checkpoint is not found.")
