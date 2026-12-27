package models

import (
	"context"
	"log"
	"sync"
	"time"
)

type WorkerPool struct{
	Securities []Security
	Concurrency int
	securityChan chan Security
	wg sync.WaitGroup
}

func(wp *WorkerPool) worker(){
	for sec := range wp.securityChan{
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := sec.GetSecurityPrice(ctx); err != nil{
			log.Println(err)
		}
		wp.wg.Done()
	}
}

func(wp *WorkerPool) Run(){
	wp.securityChan = make(chan Security, len(wp.Securities))
	for i := 0; i < wp.Concurrency; i++{
		go wp.worker()
	}

	wp.wg.Add(len(wp.Securities))
	for _, sec := range wp.Securities{
		wp.securityChan <- sec
	}

	close(wp.securityChan)
	wp.wg.Wait()
}