//go:build testzip

package main

import _ "embed"

// A Companion for testing carries the test version of the zip for the stick, and uses that instead of the newest release:
// copy it here as testzip.zip and run GOFLAGS=-tags=testzip ./build.sh. Never release such a build.
//
//go:embed testzip.zip
var testZipFile []byte

func init() { testZip = testZipFile }
