package photofit

import (
	"errors"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/picture"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// plainly is why a file was not read, without its path, which stands before it.
func plainly(err error) core.Said {
	err = tool.Pathless(err)
	var said interface{ Said() core.Said }
	if errors.As(err, &said) {
		return said.Said()
	}
	return core.Says("photofit.Why", "%v", core.A("Error", err))
}

// NotWrittenError is a copy the disk did not take.
type NotWrittenError struct{ Err error }

// Said is the whole remark, for a window that says it in its own language.
func (e *NotWrittenError) Said() core.Said { return couldNotWrite(e.Err) }

func (e *NotWrittenError) Error() string { return couldNotWrite(core.InEnglish(e.Err)).String() }

func couldNotWrite(why any) core.Said {
	return core.Says("photofit.CouldNotWrite", "the new file could not be written, %v", core.A("Error", why))
}

// Class says the disk did not cooperate.
func (e *NotWrittenError) Class() tool.Class { return tool.Reading }

// KeepsNoProfileError is a photo whose colours cannot be worked through, for a
// kind of file that would lose the profile they need.
type KeepsNoProfileError struct{ Kind picture.Kind }

// AboutSetting is the setting this is about, so a form marks its box.
func (e *KeepsNoProfileError) AboutSetting() string { return SettingSaveAs }

// Said is the whole refusal, for a window that says it in its own language.
func (e *KeepsNoProfileError) Said() core.Said {
	return tool.Said(core.Says("photofit.HasAProfile", "the photo has a colour profile this program cannot convert"),
		core.Says("photofit.WouldLoseIt", "a new %s file would lose it, and the colours would come out wrong", core.A("Kind", string(e.Kind))),
		core.Says("photofit.SaveWithProfile", "set save_as to jpg or png, which keep the profile"))
}

func (e *KeepsNoProfileError) Error() string { return e.Said().String() }

// Class says this is a mistake in the request.
func (e *KeepsNoProfileError) Class() tool.Class { return tool.Asked }

// NotAPhotoError is a file that is no picture this tool knows.
type NotAPhotoError struct{ Empty bool }

// AboutSetting is the input this is about, so a form marks its box.
func (e *NotAPhotoError) AboutSetting() string { return InputPhotos }

// Said is the whole refusal, for a window that says it in its own language.
func (e *NotAPhotoError) Said() core.Said {
	why := core.Says("photofit.TheContentSays", "the kind of a photo is told by what is in the file, whatever its name says")
	if e.Empty {
		return tool.Said(core.Says("photofit.IsEmpty", "the file is empty"), why, core.Says("photofit.GetItAgain", "copy or download the photo again"))
	}
	return tool.Said(core.Says("photofit.NoPhotoInside", "there is no photo inside this file"), why, theKinds())
}

func theKinds() core.Said {
	return core.Says("photofit.GiveAKind", "give a JPG, PNG, WebP, AVIF, JPEG XL, TIFF, BMP or GIF file")
}

func (e *NotAPhotoError) Error() string { return e.Said().String() }

// Class says this is a mistake in the request.
func (e *NotAPhotoError) Class() tool.Class { return tool.Asked }

// UnreadableError is a photo that is not read, for one of the reasons there are.
type UnreadableError struct {
	Kind picture.Kind
	Err  error
}

func unreadable(kind picture.Kind, err error) error { return &UnreadableError{Kind: kind, Err: err} }

func (e *UnreadableError) Unwrap() error { return e.Err }

// AboutSetting is the input this is about, so a form marks its box.
func (e *UnreadableError) AboutSetting() string { return InputPhotos }

// Said is the whole refusal, for a window that says it in its own language.
func (e *UnreadableError) Said() core.Said {
	switch {
	case e.Kind == picture.HEIC:
		return tool.Said(core.Says("photofit.IsHEIC", "this is a HEIC photo, which is how an iPhone saves them"),
			core.Says("photofit.HEICIsPatented", "reading it needs a video decoder covered by patents, and no free one is built in"),
			core.Says("photofit.SetCameraToJPG", "save it as JPG on the phone or in Photos first. To take photos as JPG, set Camera, Formats to Most Compatible"))
	case errors.Is(e.Err, picture.ErrSeveral):
		return tool.Said(core.Says("photofit.HoldsSeveral", "the file holds more than one picture"),
			core.Says("photofit.OnlyOneWouldStay", "an animation or a set of pages would come out as its first picture alone"),
			core.Says("photofit.SaveThePictureYouNeed", "save the picture you need on its own first"))
	case errors.Is(e.Err, picture.ErrBrighter):
		return tool.Said(core.Says("photofit.IsHDR", "this is an HDR photo, brighter than an ordinary screen can show"),
			core.Says("photofit.HDRWouldLookGrey", "written as an ordinary photo it would come out grey and flat"),
			core.Says("photofit.ExportWithoutHDR", "export it without HDR from the program that shows it"))
	case errors.Is(e.Err, picture.ErrUnread):
		return tool.Said(core.Says("photofit.IsRaw", "this is a camera RAW file"),
			core.Says("photofit.RawIsNotAPicture", "it holds what the sensor measured, and a picture has to be developed from it"),
			core.Says("photofit.ExportFromRaw", "export it as JPG from the program you develop photos in"))
	}
	// What the decoder said is left out. It is "short Huffman data" or "EOF", and
	// the two halves below already say what happened and what to do.
	return tool.Said(core.Says("photofit.CannotBeRead", "the %s in this file cannot be read", core.A("Kind", string(e.Kind))),
		core.Says("photofit.CutOrDamaged", "the file is cut short or damaged, or uses a part of the format that is not read here"),
		core.Says("photofit.OpenAndSave", "open it in a program that shows it and save it again"))
}

func (e *UnreadableError) Error() string { return e.Said().String() }

// Class says the file did not cooperate.
func (e *UnreadableError) Class() tool.Class { return tool.Reading }

// ChangedError is a file that was written to while it was read.
type ChangedError struct{}

// AboutSetting is the input this is about, so a form marks its box.
func (e *ChangedError) AboutSetting() string { return InputPhotos }

// Said is the whole refusal, for a window that says it in its own language.
func (e *ChangedError) Said() core.Said {
	return tool.Said(core.Says("photofit.Changed", "the file changed while it was read"),
		core.Says("photofit.StillBeingWritten", "something is still writing it, such as a copy or a download"),
		core.Says("photofit.WaitAndTry", "wait until it is finished and run the tool again"))
}

func (e *ChangedError) Error() string { return e.Said().String() }

// Class says the file did not cooperate.
func (e *ChangedError) Class() tool.Class { return tool.Reading }

// TooSmallError is a limit no copy of the photo gets under.
type TooSmallError struct {
	Limit, Least int64
	// Side is the longest side the photo was tried at.
	Side int
	// Keep says the width and the height had to stay.
	Keep bool
	// Kind is what the photo was to be written as.
	Kind picture.Kind
}

// AboutSetting is the setting this is about, so a form marks its box.
func (e *TooSmallError) AboutSetting() string { return SettingLimit }

// Said is the whole refusal, for a window that says it in its own language.
func (e *TooSmallError) Said() core.Said {
	what := core.Says("photofit.CannotGetUnder", "the photo cannot be made as small as %d B", core.A("Limit", e.Limit))
	why := core.Says("photofit.LeastAtAll", "even with its longer side at %d px the file is %d B", core.A("Side", e.Side), core.A("Least", e.Least))
	if e.Keep {
		why = core.Says("photofit.LeastAtItsSize", "at its width and height the smallest file is %d B", core.A("Least", e.Least))
	}
	return tool.Said(what, why, e.advice())
}

// advice names another kind of file only for a PNG, which keeps every pixel as
// it is. The others are all within a few hundred bytes of each other this small.
func (e *TooSmallError) advice() core.Said {
	switch png := e.Kind == picture.PNG; {
	case e.Keep && png:
		return core.Says("photofit.RaiseShrinkOrChange", "ask for %d B or more, set dimensions to shrink, or save it as jpg or avif", core.A("Least", e.Least))
	case e.Keep:
		return core.Says("photofit.RaiseOrShrink", "ask for %d B or more, or set dimensions to shrink", core.A("Least", e.Least))
	case png:
		return core.Says("photofit.RaiseOrChange", "ask for %d B or more, or save it as jpg or avif", core.A("Least", e.Least))
	}
	return core.Says("photofit.RaiseTheLimit", "ask for %d B or more", core.A("Least", e.Least))
}

func (e *TooSmallError) Error() string { return e.Said().String() }

// Class says this is a mistake in the request.
func (e *TooSmallError) Class() tool.Class { return tool.Asked }

// TooLongError is a photo longer than the new file can say.
type TooLongError struct{ Side int }

// AboutSetting is the input this is about, so a form marks its box.
func (e *TooLongError) AboutSetting() string { return InputPhotos }

// Said is the whole refusal, for a window that says it in its own language.
func (e *TooLongError) Said() core.Said {
	return tool.Said(core.Says("photofit.TooLong", "the photo is %d pixels long", core.A("Side", e.Side)),
		core.Says("photofit.MostSide", "no more than %d fit in the file that would be written", core.A("Most", mostSide)),
		core.Says("photofit.SetShrink", "set dimensions to shrink, or longest_side to %d or less", core.A("Most", mostSide)))
}

func (e *TooLongError) Error() string { return e.Said().String() }

// Class says this is a mistake in the request.
func (e *TooLongError) Class() tool.Class { return tool.Asked }

// TooManyPixelsError is a photo that does not fit in memory.
type TooManyPixelsError struct {
	W, H       int
	Need, Room int64
}

// AboutSetting is the input this is about, so a form marks its box.
func (e *TooManyPixelsError) AboutSetting() string { return InputPhotos }

// Said is the whole refusal, for a window that says it in its own language.
func (e *TooManyPixelsError) Said() core.Said {
	return tool.Said(core.Says("photofit.TooManyPixels", "the photo is %d by %d pixels", core.A("Width", e.W), core.A("Height", e.H)),
		core.Says("photofit.NeedsMemory", "working on it takes about %d MB of memory, and %d MB may be used for it here", core.A("Need", e.Need>>20), core.A("Room", e.Room>>20)),
		core.Says("photofit.FitsHere", "give a photo of at most %d million pixels", core.A("Most", e.Room/max(e.Need/max(int64(e.W)*int64(e.H), 1), 1)/1_000_000)))
}

func (e *TooManyPixelsError) Error() string { return e.Said().String() }

// Class says the file did not cooperate.
func (e *TooManyPixelsError) Class() tool.Class { return tool.Reading }

// NoNameError is a name that is taken, and so is every one with a number.
type NoNameError struct{ Path string }

// Said is the whole refusal, for a window that says it in its own language.
func (e *NoNameError) Said() core.Said {
	return tool.Said(core.Says("photofit.NameTaken", "%s is taken, and so are the names after it", core.A("Path", e.Path)),
		core.Says("photofit.NothingIsReplaced", "nothing that is already there is replaced"),
		core.Says("photofit.MoveThemAway", "move the copies made earlier somewhere else"))
}

func (e *NoNameError) Error() string { return e.Said().String() }

// Class says the disk did not cooperate.
func (e *NoNameError) Class() tool.Class { return tool.Reading }

// CannotWriteError is a run whose copies the disk refused wherever they were to
// go, and how many it had written by then.
type CannotWriteError struct {
	Written int64
	Into    string
	Err     error
}

// MadeIn is where the copies are that were finished.
func (e *CannotWriteError) MadeIn() string { return e.Into }

func (e *CannotWriteError) Unwrap() error { return e.Err }

// Said is the whole refusal, for a window that says it in its own language.
func (e *CannotWriteError) Said() core.Said {
	why := core.Says("photofit.NothingWritten", "none was written before that")
	if e.Written > 0 {
		why = core.SaysN("photofit.WrittenBefore", "%d copy was written before that and is whole", "%d copies were written before that and are whole", core.A("Count", e.Written))
	}
	if core.DiskFull(e.Err) {
		return tool.Said(core.Says("photofit.DiskFull", "there is no room left on the disk for the new files"), why,
			core.Says("photofit.MakeRoom", "free some space, or copy the photos to a disk that has it, and run the tool again"))
	}
	return tool.Said(couldNotWrite(e.Err), why,
		core.Says("photofit.CheckTheFolder", "check that you may write to the folder of the photo. Photos on a card or a disk you may only read from have to be copied off it first"))
}

func (e *CannotWriteError) Error() string { return e.Said().String() }

// Class says the disk did not cooperate, and when it was room that ran out.
func (e *CannotWriteError) Class() tool.Class {
	if core.DiskFull(e.Err) {
		return tool.Room
	}
	return tool.Reading
}

// StoppedError is a run somebody stopped, with what it had finished.
type StoppedError struct {
	Written int64
	Into    string
	Err     error
}

// MadeIn is where the copies are that were finished.
func (e *StoppedError) MadeIn() string { return e.Into }

func (e *StoppedError) Unwrap() error { return e.Err }

// Said is what is said about it, for a window that says it in its own language.
func (e *StoppedError) Said() core.Said {
	return core.SaysN("photofit.Stopped", "Stopped. %d new file was finished and stays", "Stopped. %d new files were finished and stay", core.A("Count", e.Written))
}

func (e *StoppedError) Error() string { return e.Said().String() }
