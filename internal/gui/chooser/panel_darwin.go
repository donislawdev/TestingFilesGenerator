//go:build darwin && !ios && cgo

package chooser

// The Objective-C below asks the open panel of AppKit, one function for each
// thing asked of a panel, and holds the panel in one small class. The class
// also keeps the list of kinds of file under the files, because AppKit gives
// an open panel no such list on any version, and a list tells which kind was
// picked only to an object it can call. Nothing else is decided there: which
// functions are called, in what order, and what an answer means are the Go
// further down.
//
// It is compiled as Objective-C and joins AppKit and the framework that names
// the kinds of file, which a program joins only by asking. Ported from QA Data
// Generator (DEC-351 there), without the save panel this window has no use
// for yet, and with the class under this program's name, since a class name
// is one for the whole process.

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework UniformTypeIdentifiers
#include <AppKit/AppKit.h>
#include <UniformTypeIdentifiers/UniformTypeIdentifiers.h>

@interface TFGChooserPanel : NSObject {
@public
	NSOpenPanel *panel;
	NSPopUpButton *kinds;
	NSMutableArray *types;
}
- (void)kindChosen:(NSPopUpButton *)sender;
@end

@implementation TFGChooserPanel
- (void)kindChosen:(NSPopUpButton *)sender
{
	panel.allowedContentTypes = types[sender.indexOfSelectedItem];
}

- (void)dealloc
{
	[kinds release];
	[types release];
	[panel release];
	[super dealloc];
}
@end

static uintptr_t chooserCreate(void)
{
	@autoreleasepool {
		if (![NSThread isMainThread]) {
			return 0;
		}
		TFGChooserPanel *held = [[TFGChooserPanel alloc] init];
		held->panel = [[NSOpenPanel openPanel] retain];
		held->types = [[NSMutableArray alloc] init];
		if (held->panel == nil) {
			[held release];
			return 0;
		}
		return (uintptr_t)held;
	}
}

static void chooserRelease(uintptr_t chooser)
{
	@autoreleasepool {
		[(TFGChooserPanel *)chooser release];
	}
}

static void chooserFolders(uintptr_t chooser)
{
	TFGChooserPanel *held = (TFGChooserPanel *)chooser;
	held->panel.canChooseFiles = NO;
	held->panel.canChooseDirectories = YES;
	held->panel.canCreateDirectories = YES;
}

static void chooserTitle(uintptr_t chooser, char *text)
{
	@autoreleasepool {
		TFGChooserPanel *held = (TFGChooserPanel *)chooser;
		held->panel.message = [NSString stringWithUTF8String:text];
	}
}

static void chooserFolder(uintptr_t chooser, char *path)
{
	@autoreleasepool {
		TFGChooserPanel *held = (TFGChooserPanel *)chooser;
		held->panel.directoryURL = [NSURL fileURLWithFileSystemRepresentation:path isDirectory:YES relativeToURL:nil];
	}
}

static int chooserKind(uintptr_t chooser, char *text, char *extensions)
{
	@autoreleasepool {
		TFGChooserPanel *held = (TFGChooserPanel *)chooser;
		@try {
			NSString *name = [NSString stringWithUTF8String:text];
			NSMutableArray *types = [NSMutableArray array];
			for (char *at = extensions; *at != 0; at += strlen(at) + 1) {
				NSString *extension = [NSString stringWithUTF8String:at];
				if (extension == nil) {
					continue;
				}
				UTType *type = [UTType typeWithFilenameExtension:extension];
				if (type != nil) {
					[types addObject:type];
				}
			}
			if (name == nil || (*extensions != 0 && types.count == 0)) {
				return 0;
			}
			if (held->kinds == nil) {
				held->kinds = [[NSPopUpButton alloc] initWithFrame:NSZeroRect pullsDown:NO];
				held->kinds.target = held;
				held->kinds.action = @selector(kindChosen:);
			}
			NSMenuItem *item = [[NSMenuItem alloc] initWithTitle:name action:NULL keyEquivalent:[NSString string]];
			[held->kinds.menu addItem:item];
			[item release];
			[held->types addObject:types];
			return 1;
		} @catch (NSException *problem) {
			return 0;
		}
	}
}

static void chooserKinds(uintptr_t chooser)
{
	@autoreleasepool {
		TFGChooserPanel *held = (TFGChooserPanel *)chooser;
		if (held->kinds == nil) {
			return;
		}
		[held->kinds sizeToFit];
		held->panel.accessoryView = held->kinds;
		held->panel.accessoryViewDisclosed = YES;
		[held->kinds selectItemAtIndex:0];
		[held kindChosen:held->kinds];
	}
}

static int chooserShow(uintptr_t chooser)
{
	@autoreleasepool {
		TFGChooserPanel *held = (TFGChooserPanel *)chooser;
		@try {
			NSModalResponse response = [held->panel runModal];
			if (response == NSModalResponseOK) {
				return 1;
			}
			if (response == NSModalResponseCancel) {
				return 0;
			}
			return -1;
		} @catch (NSException *problem) {
			return -1;
		}
	}
}

static int chooserChosen(uintptr_t chooser, char *path, int length)
{
	@autoreleasepool {
		TFGChooserPanel *held = (TFGChooserPanel *)chooser;
		return [held->panel.URL getFileSystemRepresentation:path maxLength:length];
	}
}
*/
import "C"

import (
	"bytes"
	"strings"
	"unsafe"
)

// What chooserShow answers.
const (
	shownChosen    = 1
	shownCancelled = 0
)

// Ask shows the file chooser of macOS, the open panel of AppKit, and waits for
// a person to answer.
//
// It is called on the thread that draws, which on macOS is the main thread,
// the only one AppKit shows a window from, and our window is drawn on it from
// the start. The panel runs there until it closes and the window
// waits meanwhile, so nothing in it can be pressed. Work in the background
// goes on, and what it hands to the window is drawn once the panel closes.
//
// Called on any other thread no panel is shown and the answer is Unanswered,
// as it is for a panel that cannot be made or that ends some way other than a
// person choosing or cancelling, and for a choice that names no path. The
// window then asks in a chooser of its own.
//
// A file to write is asked for in a panel of another kind, and the library the window is
// drawn with shows that one.
func Ask(question Question) Answer {
	if question.Kind == NewFile {
		return Answer{Outcome: Unanswered}
	}
	chooser := C.chooserCreate()
	if chooser == 0 {
		return Answer{Outcome: Unanswered}
	}
	defer C.chooserRelease(chooser)
	put(chooser, question)
	switch C.chooserShow(chooser) {
	case shownChosen:
	case shownCancelled:
		return Answer{}
	default:
		return Answer{Outcome: Unanswered}
	}
	path := make([]byte, C.PATH_MAX)
	if C.chooserChosen(chooser, (*C.char)(unsafe.Pointer(&path[0])), C.int(len(path))) == 0 {
		return Answer{Outcome: Unanswered}
	}
	end := bytes.IndexByte(path, 0)
	if end <= 0 {
		return Answer{Outcome: Unanswered}
	}
	return Answer{Path: string(path[:end])}
}

// put gives the panel the rest of the question: what it is for, the kinds of
// file offered and the folder to start in.
//
// A folder is chosen in a panel that shows folders alone and may make a new
// one, as the dialogs of the other systems may. A panel not given a folder to
// start in starts where macOS last left it for this program.
//
// The folder is not looked up here. This runs on the main thread, where a
// folder on a share that stopped answering would hold the window, and the
// window found it beside itself already (core.NearestFolder in its choose). A
// folder gone since is one the panel passes over.
func put(chooser C.uintptr_t, question Question) {
	if question.Title != "" {
		C.chooserTitle(chooser, text(question.Title))
	}
	if question.Kind == Folder {
		C.chooserFolders(chooser)
	} else {
		offerKinds(chooser, question)
	}
	if question.In != "" {
		C.chooserFolder(chooser, text(question.In))
	}
}

// offerKinds puts the kinds of file under the files, every file last, with
// the first one picked: the panel then shows the files of that kind and greys
// the rest out.
//
// A kind is offered by the extensions its patterns name, and macOS shows the
// files whose kind is that of an extension, or one within it. A kind naming
// no extension offers nothing and is left out, and with none left the panel
// offers every file and no list.
func offerKinds(chooser C.uintptr_t, question Question) {
	offered := 0
	for _, sort := range question.Sorts {
		if extensions := extensionsOf(sort.Patterns); len(extensions) > 0 {
			offered += int(C.chooserKind(chooser, text(sort.Name), list(extensions)))
		}
	}
	if offered == 0 {
		return
	}
	C.chooserKind(chooser, text(question.Everything), list(nil))
	C.chooserKinds(chooser)
}

// extensionsOf is the extensions a kind's patterns name, in their order.
func extensionsOf(patterns []string) []string {
	var extensions []string
	for _, pattern := range patterns {
		if extension := extensionOfPattern(pattern); extension != "" {
			extensions = append(extensions, extension)
		}
	}
	return extensions
}

// extensionOfPattern is the extension a pattern names, as "yaml" for
// "*.yaml", and nothing for a pattern that is not a star, a dot and an
// extension, which a panel offering kinds by extension cannot offer.
func extensionOfPattern(pattern string) string {
	extension, isExtension := strings.CutPrefix(pattern, "*.")
	if !isExtension || strings.ContainsAny(extension, "*?.") {
		return ""
	}
	return extension
}

// text is text the way the C above reads it, in UTF-8 ending in a zero, with
// any zero it held dropped, since it would end the text early.
func text(words string) *C.char {
	return (*C.char)(unsafe.Pointer(&encoded(words)[0]))
}

// list is texts the way chooserKind reads them, each ending in a zero and an
// empty one after the last, so no texts at all is a lone zero. An empty text
// would end the list early, and extensionsOf gives none.
func list(texts []string) *C.char {
	var joined []byte
	for _, one := range texts {
		joined = append(joined, encoded(one)...)
	}
	return (*C.char)(unsafe.Pointer(&append(joined, 0)[0]))
}

// encoded is the bytes of one text ending in a zero, without the zeros it
// held.
func encoded(words string) []byte {
	return append([]byte(strings.ReplaceAll(words, "\x00", "")), 0)
}
