package common

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sync"

	"golang.org/x/sync/errgroup"
)

type ReadWriterAt interface {
	io.ReaderAt
	io.WriterAt
	io.Closer
	Stat() (os.FileInfo, error)
}

func copyChunk[srcType ReadWriterAt, dstType ReadWriterAt](srcFile srcType, dstFile dstType, offset int64, size int, progressFunc func(int)) error {
	const bufferSize = 32 * 1024 // 32 KB buffer size
	buffer := make([]byte, bufferSize)

	for remaining := size; remaining > 0; {
		readSize := bufferSize
		if remaining < bufferSize {
			readSize = remaining
		}

		n, err := srcFile.ReadAt(buffer[:readSize], offset)
		// Moins d'octets que demandé : la source est plus courte que prévu, sans ce retour la boucle ne finirait jamais.
		if n < readSize {
			if err == nil || err == io.EOF {
				err = io.ErrUnexpectedEOF
			}
			return err
		}

		_, err = dstFile.WriteAt(buffer[:n], offset)
		if err != nil {
			return err
		}
		offset += int64(n)
		remaining -= n

		if progressFunc != nil {
			progressFunc(n)
		}
	}

	return nil
}

func copyFile[srcType ReadWriterAt, dstType ReadWriterAt](localFile srcType, remoteFile dstType, fileSize int64, progressFunc func(int)) error {
	numChunks := 16 // Number of parallel chunks
	chunkSize := (fileSize + int64(numChunks) - 1) / int64(numChunks)

	// errgroup renvoie la première erreur des morceaux au lieu d'un panic qui tuerait le processus.
	var g errgroup.Group
	for i := 0; i < numChunks; i++ {
		offset := int64(i) * chunkSize
		size := int(chunkSize)
		if offset+int64(size) > fileSize {
			size = int(fileSize - offset)
		}
		g.Go(func() error { return copyChunk(localFile, remoteFile, offset, size, progressFunc) })
	}

	return g.Wait()
}

func ParallelCopyFile(
	srcPath,
	dstPath string,
	openFile func(string) (ReadWriterAt, error),
	createFile func(string) (ReadWriterAt, error),
	progressFunc func(written int, totalWritten int64, totalSize int64),
) error {
	if openFile == nil || createFile == nil {
		return errors.New("open and create functions cannot be nil")
	}

	srcHandle, err := openFile(srcPath)
	if err != nil {
		return fmt.Errorf("failed to open source file: %s: %w", srcPath, err)
	}
	defer srcHandle.Close()

	dstHandle, err := createFile(dstPath)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %s: %w", dstPath, err)
	}
	defer dstHandle.Close()

	fileInfo, err := srcHandle.Stat()
	if err != nil {
		return fmt.Errorf("failed to get source file info: %s: %w", srcPath, err)
	}

	totalSize := fileInfo.Size()
	copiedSize := int64(0)
	// Les morceaux appellent la progression en parallèle : le verrou protège le compteur et le rappel.
	var mu sync.Mutex
	fileProgress := func(n int) {
		mu.Lock()
		defer mu.Unlock()
		copiedSize += int64(n)

		if progressFunc != nil {
			progressFunc(n, copiedSize, totalSize)
		}
	}

	if err := copyFile(srcHandle, dstHandle, fileInfo.Size(), fileProgress); err != nil {
		return fmt.Errorf("failed to copy %s to %s: %w", srcPath, dstPath, err)
	}

	// Close finalise l'écriture (vidage SFTP) : son erreur signale une copie incomplète.
	if err := dstHandle.Close(); err != nil {
		return fmt.Errorf("failed to close destination file: %s: %w", dstPath, err)
	}

	return nil
}

func CopyWithProgress(dst io.Writer, src io.Reader, progressFunc func(written int, totalWritten int64)) (int64, error) {
	if progressFunc == nil {
		return io.Copy(dst, src)
	}

	var total int64
	buf := make([]byte, 32*1024) // 32 KB buffer size
	for {
		n, err := src.Read(buf)
		if n > 0 {
			written, err := dst.Write(buf[:n])
			if err != nil {
				return total, err
			}
			total += int64(written)
			progressFunc(written, total)
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			return total, err
		}
	}

	return total, nil
}
