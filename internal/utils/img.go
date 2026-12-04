package utils

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/jpeg"
	"strings"

	"github.com/disintegration/imaging"
)

type ResizeMode string

const (
	ModeFit    ResizeMode = "fit"    // сохраняет пропорции, вписывая в рамку
	ModeResize ResizeMode = "resize" // жестко в указанный размер (без пропорций)
	ModeFill   ResizeMode = "fill"   // сохраняет пропорции + обрезает, чтобы было точно maxWidth x maxHeight
)

// decode - imaging.Decode (не стандартный image.Decode) с
// AutoOrientation: камеры телефонов пишут кадр "как увидел сенсор" +
// EXIF-тег Orientation, по которому браузер/просмотрщик поворачивает
// изображение при показе. Стандартный image.Decode этот тег игнорирует -
// декодирует сырые (неповёрнутые) пиксели; jpeg.Encode при перекодировании
// EXIF не пишет вовсе, так что любая функция этого файла, которая
// декодирует через image.Decode и потом перекодирует (resize/rotate),
// теряла исходный поворот - результат визуально переворачивался
// относительно того, как фото показывал браузер до обработки.
// imaging.Decode(..., AutoOrientation(true)) поворачивает сами пиксели по
// EXIF-тегу при декодировании, так что результат корректен уже без
// какого-либо тега.
func decode(data []byte) (image.Image, error) {
	return imaging.Decode(bytes.NewReader(data), imaging.AutoOrientation(true))
}

func ResizeImage(inputBase64 string, maxWidth, maxHeight int, mode ResizeMode, quality int) ([]byte, error) {
	commaIdx := strings.Index(inputBase64, ",")
	if commaIdx > 0 {
		inputBase64 = inputBase64[commaIdx+1:]
	}
	// Декодируем base64 в []byte
	data, err := base64.StdEncoding.DecodeString(inputBase64)
	if err != nil {
		return nil, err
	}

	// Декодируем картинку
	img, err := decode(data)
	if err != nil {
		return nil, err
	}

	// Проверяем размеры
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Если картинка меньше — всё равно перекодируем (а не возвращаем
	// исходные байты как есть), чтобы применить поворот по EXIF выше -
	// как и в reader-registration-api/internal/utils/img.go.
	if width <= maxWidth && height <= maxHeight {
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	}

	// Уменьшаем
	var resized image.Image
	switch mode {
	case ModeResize:
		resized = imaging.Resize(img, maxWidth, maxHeight, imaging.Lanczos)
	case ModeFill:
		resized = imaging.Fill(img, maxWidth, maxHeight, imaging.Center, imaging.Lanczos)
	default:
		resized = imaging.Fit(img, maxWidth, maxHeight, imaging.Lanczos)
	}

	// Кодируем обратно в JPEG (по умолчанию)
	var buf bytes.Buffer
	err = jpeg.Encode(&buf, resized, &jpeg.Options{Quality: quality})
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// ResizePhoto подгоняет фото под width x height с сохранением пропорций
// (вписывает в рамку, не обрезая). Если оба размера не заданы (<=0),
// возвращает фото как есть - без декодирования/перекодирования. Если задан
// только один из размеров, второй вычисляется пропорционально.
func ResizePhoto(photo []byte, width, height int) ([]byte, error) {
	if width <= 0 && height <= 0 {
		return photo, nil
	}

	img, err := decode(photo)
	if err != nil {
		return nil, err
	}

	var resized image.Image
	switch {
	case width > 0 && height > 0:
		resized = imaging.Fit(img, width, height, imaging.Lanczos)
	case width > 0:
		resized = imaging.Resize(img, width, 0, imaging.Lanczos)
	default:
		resized = imaging.Resize(img, 0, height, imaging.Lanczos)
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, resized, &jpeg.Options{Quality: 90}); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func RotateImage90(photo []byte) ([]byte, error) {
	// Декодируем картинку
	img, err := decode(photo)
	if err != nil {
		return nil, err
	}
	img = imaging.Rotate90(img) // 90° вправо

	// Кодируем обратно в JPEG (по умолчанию)
	var buf bytes.Buffer
	err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 100})
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func RotateImage270(photo []byte) ([]byte, error) {
	// Декодируем картинку
	img, err := decode(photo)
	if err != nil {
		return nil, err
	}
	img = imaging.Rotate270(img) // 90° вправо

	// Кодируем обратно в JPEG (по умолчанию)
	var buf bytes.Buffer
	err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 100})
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
