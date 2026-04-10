package core

import (
	"os"
	"path"
	"sync"
)

type Result struct {
	Name   string
	Size   int64
	parent string
	Child  []Result
}

func Analyze(dir string, wg *sync.WaitGroup) Result {

	dirInfo, err := os.ReadDir(dir)
	if err != nil {
		panic("someting went wrong")
	}
	result := Result{Name: dir, Size: 0, Child: make([]Result, 0)}
	var subWg sync.WaitGroup // for current dir's child dirs

	for _, subDir := range dirInfo {
		if !subDir.IsDir() {
			result.Size += getSize(path.Join(dir, subDir.Name()))
		} else {
			subWg.Add(1) // we start new goroutine for child dir
			go func() {

				res := Analyze(path.Join(dir, subDir.Name()), &subWg)
				result.Child = append(result.Child, res)
				result.Size += res.Size
			}()
		}
	}

	subWg.Wait()
	// fmt.Println(dir, result)
	wg.Done()
	return result
}

func getSize(path string) int64 {
	fileInfo, err := os.Stat(path)
	if err != nil || fileInfo == nil {
		return 0
	}
	if os.ModeSymlink == fileInfo.Mode() {
		return 0
	}
	return fileInfo.Size()
}
