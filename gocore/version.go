// Package gocore holds information about the gocore module itself.
// The reusable code lives in the module's other packages, such as semanticversion.
package gocore

import "github.com/Diaszano/gocore/semanticversion"

// Version is the released version of this module, rewritten by each release; do not change it.
// Builds from commits after a release still report that release.
var Version = semanticversion.MustNew("1.0.0")
