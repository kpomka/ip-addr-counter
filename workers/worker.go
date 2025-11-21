package workers

import (
	"context"
	"fmt"
	"net/netip"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"ip-addr-counter.org/readers"
)

// stores all ips we found and total number of records and total number of unique
type WorkerState struct {
	// stores ip bits
	// we convert ip to uint32 (there is ~4B ipv4) then split that number into 64 blocks
	// (each bit reserved for a single ip)
	IpBits []uint64
	// uint64 because of possible duplicates
	Total uint64
	// uin32 fits all unique ipv4
	TotalUnique uint32
}

func NewWorkerState() *WorkerState {
	// make array to fit all ips. 1<<32 - total unique ipv4 then /64 because we fit 64 ips as bits
	return &WorkerState{
		IpBits:      make([]uint64, uint64((1<<32)/64)),
		Total:       0,
		TotalUnique: 0,
	}
}

// add ip. checks if it an existing one and if not adds it and updates counters
func (state *WorkerState) AddIp(ip uint32) {
	if !state.HasIp(ip) {
		// index in array
		idx := ip / 64
		ptr := (*uint64)(unsafe.Pointer(&state.IpBits[idx]))
		// ip bit at idx position
		bit := uint64(1) << (ip % 64)
		// bitwise or bits
		atomic.OrUint64(ptr, bit)
		// update total unique
		atomic.AddUint32(&state.TotalUnique, uint32(1))
	}
	atomic.AddUint64(&state.Total, uint64(1))
}

// returns true for existing ip otherwise false
func (state *WorkerState) HasIp(ip uint32) bool {
	idx := ip / 64
	ptr := (*uint64)(unsafe.Pointer(&state.IpBits[idx]))
	value := atomic.LoadUint64(ptr)
	return (value & (1 << (ip % 64))) != 0
}

// worker type. stores state and starts consumer/producer loop
type IpAddrWorker struct {
	State *WorkerState
}

// returns new worker
func NewIpAddrWorker() *IpAddrWorker {
	return &IpAddrWorker{
		State: NewWorkerState(),
	}
}

// create and start producer/consumer loop
func (worker *IpAddrWorker) Start(filePath string, totalConsumers int, channelCapacity int) {
	start := time.Now()
	var wg sync.WaitGroup
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// make sure we stop processing if requested by user
	go gracefulShutdown(cancel)

	// create channel and worker state
	ips := make(chan netip.Addr, channelCapacity)
	state := NewWorkerState()

	// create reader and producer
	reader, err := readers.NewFileIpAddrReader(filePath)
	if err != nil {
		fmt.Printf("Could not open ips file")
		return
	}
	producer := NewIpAddrProducer(reader)

	wg.Add(1)
	go producer.Produce(ctx, ips, &wg)

	// create consumers
	for i := 0; i < totalConsumers; i++ {
		wg.Add(1)
		consumer := &IpAddrConsumer{State: state}
		go func() {
			go consumer.Consume(ctx, ips, &wg)
		}()
	}

	// show progress every second
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				fmt.Printf("\rtotal %+v, unique %+v, time spent %+v", state.Total, state.TotalUnique, time.Since(start))
			case <-ctx.Done():
				return
			}
		}
	}()

	wg.Wait()
	fmt.Printf("\rtotal %+v, unique %+v, time spent %+v", state.Total, state.TotalUnique, time.Since(start))
}

func gracefulShutdown(cancel context.CancelFunc) {
	killSig := make(chan os.Signal, 1)
	signal.Notify(killSig, os.Interrupt, syscall.SIGTERM)

	<-killSig
	cancel()
}
