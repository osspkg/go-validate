/*
 *  Copyright (c) 2024-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package validate

import "sync/atomic"

var _global atomic.Value

func init() {
	_global.Store(New())
}

func Global() *Validator {
	return _global.Load().(*Validator)
}

func SetGlobal(v *Validator) {
	if v == nil {
		return
	}
	_global.Store(v)
}
