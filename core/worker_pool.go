package core

import (
	"fmt"
	"os"
	"path"
	"sync"
	"time"
)

type Job struct {
	dir    string
	parent string
}

const (
	MAX = 8
)

func Worker_pool(dir string, waitg *sync.WaitGroup) {

	jobs := make(chan Job, 100)
	result := make(chan Result)
	var wg sync.WaitGroup
	var rwg sync.WaitGroup
	rwg.Add(1)
	go func() {
		// before launching goroutines we start listening as we have unbuffered channels
		start := time.Now()
		for res := range result {
			fmt.Println(res.Name, "\t", res.Size, "\t parent:", res.parent)
		}
		fmt.Println(time.Since(start).Seconds())
		rwg.Done()

	}()
	for range MAX {
		go worker(jobs, result, &wg)
	}
	wg.Add(1)                         // start with first job
	jobs <- Job{dir: dir, parent: ""} //add first job in job channel
	go func() {
		wg.Wait()     // we wait here so that this function waits for all sub-dirs to be analyzed
		close(jobs)   // close jobs
		close(result) // close results so go-routine listening also stops

	}()
	rwg.Wait()
	waitg.Done()
}

func worker(jobs chan Job, result chan Result, wg *sync.WaitGroup) {

	// worker goroutines listen to jobs continuously
	// worker stops when job channel is closed
	for job := range jobs {
		stat, err := os.Stat(job.dir)
		if err != nil {
			panic(err)
		}
		if stat.Mode().Perm() == 0 || os.ModeSymlink == stat.Mode() {
			wg.Done()
			continue
		}
		dirInfo, err := os.ReadDir(job.dir)
		if err != nil {

			panic(err)

		}
		dirResult := Result{Name: job.dir, Size: 0, parent: job.parent}
		for _, subDir := range dirInfo {
			if subDir.IsDir() {
				wg.Add(1) // on sub-dir, add one more job in job channel
				go func() {
					jobs <- Job{dir: path.Join(job.dir, subDir.Name()), parent: job.dir}

				}()
			} else {
				dirResult.Size += getSize(path.Join(job.dir, subDir.Name()))
			}
		}
		// once directory is analyzed, push it in result channel
		result <- dirResult
		wg.Done() // decrement count for this sub-dir
	}
}
