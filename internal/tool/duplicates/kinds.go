package duplicates

import (
	"path"
	"strings"
)

// The kinds of file somebody looks for copies of.
const (
	kindAll       = "all"
	kindPictures  = "pictures"
	kindVideos    = "videos"
	kindMusic     = "music"
	kindDocuments = "documents"
)

// endings are the endings of the names of each kind. Told by the name because
// the content is not read before two files have one size, and the endings are
// those cameras, phones and office programs write.
var endings = map[string]string{
	kindPictures: "jpg jpeg jpe jfif png gif bmp tif tiff webp avif heic heif jxl jp2 svg ico psd " +
		"dng cr2 cr3 nef nrw arw orf rw2 raf pef srw",
	kindVideos:    "mp4 m4v mov avi mkv webm wmv mpg mpeg mts m2ts 3gp 3g2 flv vob ogv",
	kindMusic:     "mp3 m4a aac flac wav ogg oga opus wma aif aiff mid midi amr ape",
	kindDocuments: "pdf doc docx docm odt rtf txt md xls xlsx xlsm ods csv ppt pptx pptm odp epub mobi pages numbers key",
}

func kinds() []string {
	return []string{kindAll, kindPictures, kindVideos, kindMusic, kindDocuments}
}

// endingsOf is the endings of one kind, or nil for every file.
func endingsOf(kind string) map[string]bool {
	list, ok := endings[kind]
	if !ok {
		return nil
	}
	out := map[string]bool{}
	for _, ending := range strings.Fields(list) {
		out[ending] = true
	}
	return out
}

func (w wanted) takes(name string) bool {
	return w.kind == nil || w.kind[strings.ToLower(strings.TrimPrefix(path.Ext(name), "."))]
}

// keptBySystem are files a file manager leaves in a folder to remember how it
// showed it. Nobody put them there, nobody would miss one, and every photo
// folder that was ever opened on a Mac has one of its own - so none is reported,
// and none makes a folder differ from its copy.
var keptBySystem = map[string]bool{
	".ds_store":   true,
	".localized":  true,
	"desktop.ini": true,
	"thumbs.db":   true,
	"ehthumbs.db": true,
}
