package main

import (
	"errors"
	"fmt"
	"net"
	"sync"
	"syscall"
)

const maxPortNum = 65535

type portScanResult struct {
	PortNum int
	IsOpen  bool
}

func main() {

	// кол-во одновременных воркеров (соединений)
	// если не ограничивать, может вылезти ошибка too many open files (зависит на ОС, на debian wsl удалось добиться только при искусственном ограничении в системе)
	workersCount := 500
	portsChan := make(chan int, workersCount)
	// первый элемент не используем, чтобы было проще обращаться к портам через индексацию
	scanResultArr := [maxPortNum + 1]portScanResult{}

	wg := sync.WaitGroup{}

	for range workersCount {
		wg.Go(func() {

			for portNum := range portsChan {
				result, err := isOpenPort(portNum)
				if err != nil {
					fmt.Println(err)
					continue // пропускаем недоступные для сканирования порты
				}
				// безопасная операция т.к. горутины пишут только в свои ячейки, без перезаписи
				scanResultArr[portNum] = result
			}
		})
	}

	go func() {
		for i := 1; i <= maxPortNum; i++ {
			portsChan <- i
		}
		close(portsChan)
	}()

	wg.Wait()

	for _, v := range scanResultArr {
		if v.IsOpen {
			fmt.Printf("port %d is open\n", v.PortNum)
		}
	}
}

func isOpenPort(portNum int) (portScanResult, error) {
	conn, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", portNum))
	if err != nil {
		// просбрасываем ошибки too many open files
		if errors.Is(err, syscall.EMFILE) || errors.Is(err, syscall.ENFILE) {
			return portScanResult{}, fmt.Errorf("port %d: too many open files: %w", portNum, err)
		}
		return portScanResult{PortNum: portNum, IsOpen: false}, nil // порт закрыт
	}
	defer conn.Close()
	return portScanResult{PortNum: portNum, IsOpen: true}, nil
}
