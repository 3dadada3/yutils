package yutils

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// golang判断文件或文件夹是否存在的方法为使用`os.Stat()`函数返回的错误值进行判断：
// 如果返回的错误为nil，说明文件或文件夹存在
// 如果返回的错误类型使用`os.IsNotExist()`判断为`true`，说明文件或文件夹不存在
// 如果返回的错误为其他类型，则不确定是否存在
func PathExists(path string) (bool, error) {
	os.Lstat(path)
	_, err := os.Stat(path)
	if err == nil {
		return true, nil //文件存在
	}
	if os.IsNotExist(err) { //文件不存在
		return false, nil
	}
	return false, err //不确定是否存在
}

// IsFile 判断是否是文件
func IsFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}

// IsDir 判断是否是目录
func IsDir(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// =========================
// 创建
// =========================

// CreateFile 创建文件（自动创建父目录）
func CreateFile(path string) (*os.File, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	return os.Create(path)
}

// CreateDir 创建目录
func CreateDir(path string) error {
	return os.MkdirAll(path, 0755)
}

// =========================
// 删除
// =========================

// Remove 删除文件或目录
func Remove(path string) error {
	return os.RemoveAll(path)
}

// =========================
// 拷贝
// =========================

// CopyFile 拷贝文件
func CopyFile(src, dst string) error {
	if !IsFile(src) {
		return errors.New("source is not a file")
	}

	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	if err := CreateDir(filepath.Dir(dst)); err != nil {
		return err
	}

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}

// CopyDir 拷贝目录（递归）
func CopyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		target := filepath.Join(dst, rel)

		if info.IsDir() {
			return os.MkdirAll(target, info.Mode())
		}

		return CopyFile(path, target)
	})
}

// =========================
// 读取/写入
// =========================

// ReadFile 读取文件
func ReadFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// WriteFile 写入文件（覆盖）
func WriteFile(path string, data []byte) error {
	if err := CreateDir(filepath.Dir(path)); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// AppendFile 追加写入
func AppendFile(path string, data []byte) error {
	if err := CreateDir(filepath.Dir(path)); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.Write(data)
	return err
}

// =========================
// 文件信息
// =========================

type FileInfo struct {
	Name    string
	Size    int64
	Mode    fs.FileMode
	ModTime time.Time
	IsDir   bool
}

// Stat 获取文件信息
func Stat(path string) (*FileInfo, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	return &FileInfo{
		Name:    info.Name(),
		Size:    info.Size(),
		Mode:    info.Mode(),
		ModTime: info.ModTime(),
		IsDir:   info.IsDir(),
	}, nil
}

// =========================
// MD5
// =========================

// MD5 计算文件MD5
func MD5(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := md5.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

// =========================
// 遍历
// =========================

// WalkFiles 遍历目录下所有文件（包含子目录）
func WalkFiles(root string) ([]string, error) {
	var files []string

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			files = append(files, path)
		}
		return nil
	})

	return files, err
}

// WalkDirs 遍历目录
func WalkDirs(root string) ([]string, error) {
	var dirs []string

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			dirs = append(dirs, path)
		}
		return nil
	})

	return dirs, err
}
