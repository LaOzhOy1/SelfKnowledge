package main

import (
	"bufio"
	"io"
	"io/fs"
	"os"
)

// 内存允许的情况下
// bufio.Reader 缓冲读取（默认 4KB），减少 read() 系统调用次数
// io.ReadFull() 单次读取整个文件，避免多次 Read
// 提前分配 data 缓冲区，避免 append 扩容
func readFile(filename string) []byte {
	file, _ := os.OpenFile(filename, os.O_RDONLY, fs.ModePerm)
	defer func() {
		file.Close()
	}()
	stat, _ := os.Stat("print.go")
	reader := bufio.NewReader(file)

	//if info, err := f.Stat(); err == nil {
	//		size64 := info.Size()
	//		if int64(int(size64)) == size64 {
	//			size = int(size64)
	//		}
	//	}
	//	size++ // one byte for final read at EOF

	// If a file claims a small size, read at least 512 bytes.
	// In particular, files in Linux's /proc claim size 0 but
	// then do not work right if read in small pieces,
	// so an initial read of 1 byte would not work correctly.
	//if size < 512 {
	//	size = 512
	//}

	// data := make([]byte, 0, size)
	//	for {
	//		n, err := f.Read(data[len(data):cap(data)])
	//		data = data[:len(data)+n]
	//		if err != nil {
	//			if err == io.EOF {
	//				err = nil
	//			}
	//			return data, err
	//		}
	//
	//		if len(data) >= cap(data) {
	//			d := append(data[:cap(data)], 0)
	//			data = d[:len(data)]
	//		}
	//	}

	buf := make([]byte, stat.Size())

	_, err := io.ReadFull(reader, buf)
	if err != nil && err != io.EOF {
		return nil
	}
	return buf
}
func fileExists(path string) bool {
	_, err := os.Stat(path)
	if err != nil {
		// 文件不存在（IsNotExist），或有其他错误（如无权限）
		return !os.IsNotExist(err)
	}
	return true
}

// 文件写入
func writeFile(filename string) error {
	//exists := fileExists(filename)
	//if exists {
	//	return nil
	//}
	data := readFile("print.go")

	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, fs.ModePerm)
	if err != nil {
		return err
	}

	writer := bufio.NewWriter(file)
	//大批量写入
	_, err = writer.Write(data)
	if err != nil {
		return err
	}
	// ⚠️ 必须 Flush() 确保数据真正写入磁盘！
	return writer.Flush()
}

func ioUtil() error {
	// 一次性读取所有内容（适合小文件）
	data, err := os.ReadFile("example.txt") // Go 1.16+
	if err != nil {
		return err
	}

	// 一次性写入所有内容
	err = os.WriteFile("output.txt", data, 0644)
	return err
}
