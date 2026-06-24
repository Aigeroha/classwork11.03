package main 

import (
	"fmt"
	"time"
	"math/rand"
)

// ЗАДАНИЕ 1: 2 курьера и кто доставил заказ первым 
func task1() {
	fmt.Println("Гонка 2-х курьеров")

	courier1Chan := make(chan string)
	courier2Chan := make(chan string)

	
	go func() {
		
		duration := time.Duration(rand.Intn(5)+1) * time.Second
		time.Sleep(duration)
		courier1Chan <- "Курьер 1 доставил заказ"
	}()

	// Запуск второго курьера
	go func() {
		duration := time.Duration(rand.Intn(5)+1) * time.Second
		time.Sleep(duration)
		courier2Chan <- "Курьер 2 доставил заказ"
	}()

	
	select {
	case courier1 := <-courier1Chan:
		fmt.Println("Выиграл:", courier1)
	case courier2 := <-courier2Chan:
		fmt.Println("Выиграл:", courier2)
	}
}

// ЗАДАНИЕ 2: 2 канала answer and timeout
func task2() {
	fmt.Println("Answer or timeout")

	answer := make(chan int)
	timeout := make(chan bool)

	
	go func() {
		duration := time.Duration(rand.Intn(5)+1) * time.Second
		time.Sleep(duration)
		answer <- 1
	}()

	
	go func() {
		time.Sleep(3 * time.Second)
		timeout <- true
	}()

	
	select {
	case ans := <-answer:
		if ans == 1 {
			fmt.Println("Answer right")
		} else {
			fmt.Println("Answer wrong")
		}
	case <-timeout:
		fmt.Println("Timeout (；′⌒`) no answer")
	}
}

type DeviceStatus struct {
	name       string
	percentage int
}

// ЗАДАНИЕ 3: Мониторинг батареи
func task3() {
	fmt.Println("Battary charge monitoring")

	
	batteryChan := make(chan DeviceStatus)

	startDevice := func(name string, startCharge int) {
		go func() {
			charge := startCharge
			for charge > 0 {
				
				charge -= rand.Intn(11) + 5
				if charge < 0 {
					charge = 0
				}

				
				batteryChan <- DeviceStatus{name: name, percentage: charge}

				
				if charge == 0 {
					break
				}
				
				time.Sleep(500 * time.Millisecond)
			}
		}()
	}

	
	startDevice("Phone", 45)
	startDevice("Watch", 30)
	startDevice("Laptop", 50)

	
	endTime := time.After(4 * time.Second)

	for {
		select {
		case status := <-batteryChan:
			fmt.Printf("Device: %s | Charge: %d%%\n", status.name, status.percentage)
			if status.percentage < 20 && status.percentage > 0 {
				fmt.Printf("Low battery level on device %s!\n", status.name)
			} else if status.percentage == 0 {
				fmt.Printf("Device %s is completely discharged.\n", status.name)
			}
		case <-endTime:
			
			fmt.Println("Monitoring time ended.")
			return
		}
	}
}

func main() {
	
	rand.Seed(time.Now().UnixNano())

	task1()
	task2()
	task3()
}