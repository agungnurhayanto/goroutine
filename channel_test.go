package belajargolanggoroutine

import (
	"fmt"
	"strconv"
	"testing"
	"time"
)

func TestCreateChannel(t *testing.T) {
	channel := make(chan string)
	defer close(channel) // channel wajib di close agar tidak memory leak, gunakan defer agar selalu terpanggil

	go func() {
		time.Sleep(2 * time.Second)
		channel <- "Agung Nurhayanto"
		fmt.Println("Selesai Mengirim data ke channel")
	}()

	data := <-channel
	fmt.Println(data)

	time.Sleep(5 * time.Second)
}

func GiveMeResponse(cnl chan string) {
	time.Sleep(2 * time.Second)

	cnl <- "Agung Nurhayanto"

	time.Sleep(2 * time.Second)

	fmt.Println("Berhasil kirim data ke channel")
}

func TestChannelAsParameter(t *testing.T) {
	cnl := make(chan string)
	defer close(cnl)

	go GiveMeResponse(cnl)

	data := <-cnl
	fmt.Println(data)

	time.Sleep(5 * time.Second)
}

// fungsi channel hanya untuk mengirim data di tandai dengan channel chan<- string
func OnlyIn(channel chan<- string) {
	time.Sleep(2 * time.Second)

	channel <- "Agung Nurhayanto"
}

// fungsi channel hanya untuk menerima  data di tandai dengan channel <-chan string
func OnlyOut(channel <-chan string) {
	data := <-channel
	fmt.Println(data)
}

func TestInOutChannel(t *testing.T) {

	channel := make(chan string)
	defer close(channel)

	go OnlyIn(channel)
	go OnlyOut(channel)

	time.Sleep(5 * time.Second)

}

func TestBufferedchannel(t *testing.T) {
	channel := make(chan string, 3) // dengan mengisikan , 3 di belakang make chan maka itu buffered /
	//  menyimpan jadi tidak error jika tidak di terima datanya
	defer close(channel)

	go func() {
		channel <- "Agung"
		channel <- "Agung"
		channel <- "Agung"
		channel <- "Agung"

	}()

	// ini receiver, selama ada penerima data ke channel nya buffer tidak masalah, kalo ini saya disable maka eror
	go func() {
		fmt.Println(<-channel)
		fmt.Println(<-channel)
		fmt.Println(<-channel)
		fmt.Println(<-channel)

	}()

	time.Sleep(2 * time.Second)
	fmt.Println("Selesai")

}

func TestRangeChanel(t *testing.T) {
	channel := make(chan string)

	go func() {
		for i := 0; i < 10; i++ {
			channel <- "Perulangan ke " + strconv.Itoa(i)
		}
		close(channel)
	}()

	for data := range channel {
		fmt.Println("Menerima Data", data)
	}

	fmt.Println("Selesai")
}

func TestDefaultSelectChannel(t *testing.T) {
	channel1 := make(chan string)
	channel2 := make(chan string)
	defer close(channel1)
	defer close(channel2)

	go GiveMeResponse(channel1)
	go GiveMeResponse(channel2)

	counter := 0
	for {
		select {
		case data := <-channel1:
			fmt.Println("Data dari Chanel 1", data)
			counter++
		case data := <-channel2:
			fmt.Println("data dari channel 2", data)
			counter++
		default:
			fmt.Println("Menunggu Data")
		}

		if counter == 2 {
			break
		}
	}
}
