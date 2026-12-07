/*
 *  Copyright (c) 2024-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package main

import (
	"context"
	"fmt"

	"go.osspkg.com/validate"
)

func greaterThan(_ context.Context, value, min int) error {
	if value <= min {
		return fmt.Errorf("must be greater than %d", min)
	}
	return nil
}

func main() {
	v := validate.New()
	if err := v.Register(validate.Rule{
		Name:   "gt",
		Handle: validate.GenericHandlerFunc(greaterThan),
	}); err != nil {
		panic(err)
	}

	err := v.Validate(context.Background(), func(c validate.Callback) {
		c.Require("gt", 25, 18)
		c.Optional("gt", 0, 18) // Skipped because zero is optional.
	})
	if err != nil {
		panic(err)
	}

	fmt.Println("valid")
}
