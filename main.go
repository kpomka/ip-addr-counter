package main

import (
	"flag"

	"ip-addr-counter.org/workers"
)

/*
approach

- create worker which will be responsible for creating and starting producer/consumer loop
- producer reads file stream and parses data
- consumer receives data and updates the state
- when done - report results (number of total and unique)

additional

- make app handles errors
- make sure app stops gracefully
- app prints progress
- unit tests if possible

unknowns

- had to google how to store and convert ip efficiently (ips bitset)

*/

var (
	channelCapacity = 1000 // channel's buffer capacity
	totalConsumers  = 1    // can be changed to larger number but 1 consumer seems to yield better results
)

func main() {
	// get filepath from args
	filePath := flag.String("f", "ips", "-f=/d/data/ip-addresses")
	flag.Parse()

	worker := workers.NewIpAddrWorker()
	worker.Start(*filePath, totalConsumers, channelCapacity)
}
