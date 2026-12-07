/*
 *  Copyright (c) 2024-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package validate

import "testing"

func TestSetGlobal(t *testing.T) {
	original := Global()
	defer SetGlobal(original)

	v := New()
	SetGlobal(v)
	if Global() != v {
		t.Fatalf("SetGlobal(): expected %p, got %p", v, Global())
	}

	SetGlobal(nil)
	if Global() != v {
		t.Fatalf("SetGlobal(nil): global must not be reset, got %p", Global())
	}

	SetGlobal(original)
	if Global() != original {
		t.Fatalf("SetGlobal(original): expected %p, got %p", original, Global())
	}
}
