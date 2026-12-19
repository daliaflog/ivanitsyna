package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

var (
	ErrUnsupportedFile       = errors.New("unsupported file")
	ErrOffsetExceedsFileSize = errors.New("offset exceeds file size")
)

// Copy пропускает offset байтов в исходном файле и копирует не более limit байтов.
// При limit == 0 копирует до конца файла.
func Copy(fromPath, toPath string, offset, limit int64) error {
	if offset < 0 || limit < 0 {
		return os.ErrInvalid
	}

	info, err := os.Stat(fromPath)
	if err != nil {
		return err
	}

	if !info.Mode().IsRegular() {
		return ErrUnsupportedFile
	}

	if offset > info.Size() {
		return ErrOffsetExceedsFileSize
	}

	if dst, e := os.Stat(toPath); e == nil && (!dst.Mode().IsRegular() || os.SameFile(info, dst)) {
		return ErrUnsupportedFile
	}

	src, err := os.Open(fromPath)
	if err != nil {
		return err
	}

	defer src.Close()

	dst, err := os.Create(toPath)
	if err != nil {
		return err
	}

	size := info.Size() - offset

	if limit > 0 {
		size = min(limit, size)
	}

	err = copyProgress(dst, io.NewSectionReader(src, offset, size), size, os.Stderr)

	return errors.Join(err, dst.Close())
}

// copyProgress копирует данные по частям и сообщает о ходе копирования через log.
func copyProgress(dst io.Writer, src io.Reader, size int64, log io.Writer) error {
	var copied int64

	last := -1

	for copied < size {
		n, err := io.CopyN(dst, src, min(size-copied, 128*1024))
		if err != nil {
			return err
		}

		copied += n
		percent := int(float64(copied) / float64(size) * 100)

		if percent != last && percent < 100 {
			fmt.Fprintf(log, "\r%3d%%", percent)
			last = percent
		}
	}

	fmt.Fprintln(log, "\r100%")

	return nil
}
