package oracle

// The reference tool for DICOM files. pydicom and GDCM share no code, and both
// decode the picture: they have to come to the same pixels, and to a picture
// that is not all of one shade, unless it is too low to reach below its label.
const pythonDicomScript = `
import sys

def refuse(why):
    print("FAIL", str(why).replace("\\n", " ")[:300]); sys.exit(1)

try:
    import gdcm
    import numpy
    import pydicom
except ImportError:
    print("SKIP no pydicom, numpy or gdcm"); sys.exit(0)

path = sys.argv[1]
try:
    d = pydicom.dcmread(path)
    first = d.pixel_array
    for wanted in ("SOPClassUID", "StudyInstanceUID", "SeriesInstanceUID", "Modality", "PatientName"):
        getattr(d, wanted)
except Exception as exc:
    refuse(f"pydicom: {exc}")
r = gdcm.ImageReader()
r.SetFileName(path)
if not r.Read():
    refuse("gdcm does not read the file")
image = r.GetImage()
kind = numpy.uint16 if image.GetPixelFormat().GetBitsAllocated() == 16 else numpy.uint8
second = numpy.frombuffer(image.GetBuffer().encode("utf-8", "surrogateescape"), kind)
if not numpy.array_equal(first.ravel(), second):
    refuse("pydicom and gdcm come to different pixels")
if min(d.Rows, d.Columns) >= 32 and first.min() == first.max():
    refuse("every pixel is of one shade")
print("OK", first.shape)
`
