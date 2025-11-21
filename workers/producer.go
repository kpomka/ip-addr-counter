package workers

import (
	"context"
	"fmt"
	"net/netip"
	"sync"

	"ip-addr-counter.org/readers"
)

// producer structure
type IpAddrProducer struct {
	Reader readers.IpAddrReader
}

// creates new producer
func NewIpAddrProducer(reader readers.IpAddrReader) *IpAddrProducer {
	return &IpAddrProducer{
		Reader: reader,
	}
}

// start reading from reader and sending ips to channel
func (producer *IpAddrProducer) Produce(ctx context.Context, ips chan<- netip.Addr, wg *sync.WaitGroup) {
	defer wg.Done()
	defer close(ips)

	reader := producer.Reader
	for {
		ip, err := reader.Next()
		if err != nil {
			fmt.Printf("error: %+v\n", err)
			break
		}

		if reader.EOF() {
			break
		}

		select {
		case ips <- ip:
		case <-ctx.Done():
			return
		}
	}
}
