// SPDX-License-Identifier: MIT
package main

import _ "embed"

const appVersion = "0.3.6"
const projectAuthor = "zombiedolphin"

// Keep the notices in the standalone executable so they can be read without
// downloading or carrying extra files.
//
//go:embed LICENSE
var projectLicense string

//go:embed third_party/Go-LICENSE.txt
var goLicense string

//go:embed third_party/Go-PATENTS.txt
var goPatents string
