
import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"

	"github.com/atotto/clipboard"

	"fastpass/bmp"
	_ "image/png"
	"syscall"
	"unsafe"
)

const (
	cfBitmap      = 2
	cfDib         = 8
	cfUnicodetext = 13
	cfDibV5       = 17
	gmemFixed     = 0x0000
)

type infoHeader struct {
	iSize          uint32
	iWidth         uint32
	iHeight        uint32
	iPLanes        uint16
	iBitCount      uint16
	iCompression   uint32
	iSizeImage     uint32
	iXPelsPerMeter uint32
	iYPelsPerMeter uint32
	iClrUsed       uint32
	iClrImportant  uint32
}

var (
	user32                     = syscall.MustLoadDLL("user32")
	openClipboard              = user32.MustFindProc("OpenClipboard")
	closeClipboard             = user32.MustFindProc("CloseClipboard")
	getClipboardData           = user32.MustFindProc("GetClipboardData")
	isClipboardFormatAvailable = user32.MustFindProc("IsClipboardFormatAvailable")

	kernel32     = syscall.NewLazyDLL("kernel32")
	globalLock   = kernel32.NewProc("GlobalLock")
	globalUnlock = kernel32.NewProc("GlobalUnlock")
)

func GetClipboardImage() (image.Image, error) {
	const (
		fileHeaderLen = 14
		infoHeaderLen = 40
	)

	r, _, err := openClipboard.Call(0)
	if r == 0 {
		return nil, errors.New("打开剪切板错误")
	}
	defer closeClipboard.Call()

	r, _, err = isClipboardFormatAvailable.Call(cfDib)
	if r == 0 {
		return nil, errors.New("剪切板为空")
	}

	h, _, err := getClipboardData.Call(cfDib)
	if r == 0 {
		return nil, errors.New("获取剪切板数据错误，" + err.Error())
	}

	pdata, _, err := globalLock.Call(h)
	if pdata == 0 {
		return nil, errors.New("加锁失败，" + err.Error())
	}

	h2 := (*infoHeader)(unsafe.Pointer(pdata))

	dataSize := h2.iSizeImage + fileHeaderLen + infoHeaderLen

	if h2.iSizeImage == 0 && h2.iCompression == 0 {
		iSizeImage := h2.iHeight * ((h2.iWidth*uint32(h2.iBitCount)/8 + 3) &^ 3)
		dataSize += iSizeImage
	}

	data := new(bytes.Buffer)
	binary.Write(data, binary.LittleEndian, uint16('B')|(uint16('M')<<8))
	binary.Write(data, binary.LittleEndian, uint32(dataSize))
	binary.Write(data, binary.LittleEndian, uint32(0))
	const sizeof_colorbar = 0
	binary.Write(data, binary.LittleEndian, uint32(fileHeaderLen+infoHeaderLen+sizeof_colorbar))

	j := 0
	for i := fileHeaderLen; i < int(dataSize); i++ {
		binary.Write(data, binary.BigEndian, *(*byte)(unsafe.Pointer(pdata + uintptr(j))))
		j++
	}

	originalImage, err := bmp.Decode(data)
	if err != nil {
		return nil, errors.New("解码数据失败，" + err.Error())
	}

	r, _, err = globalUnlock.Call(h)
	if r == 0 {
		if err.(syscall.Errno) != 0 {
			closeClipboard.Call()
		}
	}
	closeClipboard.Call()

	return originalImage, nil
}

func GetClipboardText() {
	clipboardText, _ := clipboard.ReadAll()
	clipboard.WriteAll(clipboardText)
}