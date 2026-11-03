// Copyright (c) 2022 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package testutils

import "testing"

// Setenv set environment variable temporarily for testing
// note: not safe in parallel (when t.Parallel() is called before)
func Setenv(t *testing.T, key, value string) {
	t.Helper()
	t.Setenv(key, value)
}
