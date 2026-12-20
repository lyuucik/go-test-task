package main

import (
	"errors"
	"fmt"
	"net"
	"sync"
	"syscall"
)

func main() {

	// кол-во одновременных воркеров (соединений)
	// если не ограничивать, может вылезти ошибка too many open files (зависит на ОС, на debian wsl удалось добиться только при искусственном ограничении в системе)
	workersCount := 500
	portsChan := make(chan int, workersCount)
	wg := sync.WaitGroup{}

	for i := range workersCount {
		wg.Go(func() {

			for portNum := range portsChan {
				result, err := isOpenPort(portNum)
				if err != nil {
					fmt.Println(err)
				}
				if result {
					fmt.Printf("port %d is open (worker %d)\n", portNum, i)
				}
			}
		})
	}

	for i := 1; i <= 65535; i++ {
		portsChan <- i
	}
	close(portsChan)

	wg.Wait()
}

func isOpenPort(portNum int) (bool, error) {
	conn, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", portNum))
	if err != nil {
		// просбрасываем ошибки too many open files
		if errors.Is(err, syscall.EMFILE) || errors.Is(err, syscall.ENFILE) {
			return false, fmt.Errorf("port %d: too many open files: %w", portNum, err)
		}
		return false, nil // порт закрыт
	}
	defer conn.Close()
	return true, nil
}
