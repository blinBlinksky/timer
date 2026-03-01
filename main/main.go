package main

import (
	"fmt"
	"time"
	"log"
	"os"
	"strings"
	"github.com/gopxl/beep"
	"github.com/gopxl/beep/wav"
	"github.com/gopxl/beep/speaker"
	"strconv"
)

func main() {
	currentTime := time.Now()

	minsToAdd := 25 //defautl


	f, err := os.Open("beep.wav")
	if err != nil {
		log.Fatal(err)
	}

	streamer, format, err := wav.Decode(f)

	if err != nil {
		log.Fatal(err)
	}


	defer streamer.Close()

	speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))


	for i := 1; i < len(os.Args); i = i + 2 {
		if (strings.HasPrefix(os.Args[i], "-t")) {
			intValue, _ := strconv.Atoi(os.Args[i+1])
			minsToAdd = intValue
		}
	}
	
	futureTime := currentTime.Add(time.Duration(minsToAdd) * time.Minute)




	for time.Now().Before(futureTime) {

		diff := time.Time.Sub(futureTime, time.Now());
		fmt.Print("\033[2J\033[H")
		fmt.Println("time left: ", diff) // cut til sec
		time.Sleep(200 * time.Millisecond)
		
	}
	
	done := make(chan bool)
	speaker.Play(beep.Seq(streamer, beep.Callback(func() {
		done <- true
	})))

	<-done


}
