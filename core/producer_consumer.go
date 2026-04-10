package core

import (
	"fmt"
	"os"
	"path"
	"sync"
)

func Producer_consumer(dir string, pwg *sync.WaitGroup) {
	// MAX
	jobs := make(chan Job)
	result := make(chan Result)
	var wg sync.WaitGroup
	wg.Add(1)
	jobs <- Job{dir: dir, parent: ""}
	go producer(dir, &wg, jobs)

	for range MAX {
		go consumer(jobs, result, &wg)
	}

	go func() {
		for res := range result {
			fmt.Println(res)
		}
	}()
	wg.Wait()
	close(jobs)
	close(result)
	pwg.Done()
}

func producer(dir string, wg *sync.WaitGroup, jobs chan Job) {
	dirInfo, err := os.ReadDir(dir)
	if err != nil {
		panic(err)
	}
	for _, subDir := range dirInfo {
		if subDir.IsDir() {
			wg.Add(1) // on sub-dir, add one more job in job channel
			jobs <- Job{dir: path.Join(dir, subDir.Name()), parent: dir}
			go producer(path.Join(dir, subDir.Name()), wg, jobs)
		}
	}
}
func consumer(jobs chan Job, result chan Result, wg *sync.WaitGroup) {
	for job := range jobs {
		dirResult := Result{Name: job.dir, Size: 0, parent: job.parent}
		dirInfo, err := os.ReadDir(job.dir)
		if err != nil {
			panic(err)
		}
		for _, subDir := range dirInfo {
			if !subDir.IsDir() {
				dirResult.Size += getSize(path.Join(job.dir, subDir.Name()))
			}
		}
		result <- dirResult
		wg.Done()
	}
}
