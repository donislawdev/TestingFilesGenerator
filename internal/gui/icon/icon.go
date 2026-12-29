// Package icon carries the picture the desktop shows for this program.
//
// Why a package of its own holding bytes and nothing else. The package that
// opens the window needs the library it is drawn with and the system under it, so
// a guard asking what we actually ship could not read it everywhere. Bytes import
// nothing, so they can be read whatever the build.
//
// The picture is a file with our three chickpeas on it and a torn file behind
// it: this program makes test files and breaks them. The files here kept the
// name of the chickpeas, because released packages link to it.
//
// It is drawn by tools/appicon.py from shapes, so there is no
// artwork anybody else made anywhere in this repository and nothing to
// attribute. See docs/LICENSING.md.
package icon

import _ "embed"

// PNG is the application icon, 256 px square with an alpha channel.
//
// One size rather than a set. The system scales it down and is handed one
// picture, and the sizes a person meets it at were checked by looking at
// them - tools/appicon.py --sheet draws every size on a light and a dark
// background, which is the only way to judge an icon that is 16 px in a
// taskbar and 512 px in an installer.
//
//go:embed chickpea.png
var PNG []byte
