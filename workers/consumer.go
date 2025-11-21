package workers

import (
	"context"
	"net/netip"
	"sync"

	"ip-addr-counter.org/utils"
)

// consumer structure
type IpAddrConsumer struct {
	State *WorkerState
}

// start consuming
func (consumer *IpAddrConsumer) Consume(ctx context.Context, ips <-chan netip.Addr, wg *sync.WaitGroup) {
	defer wg.Done()

	// loop with graceful shutdown and check on input channel closure
	for {
		select {
		case ip, ok := <-ips:
			if !ok {
				return
			}

			// if ip != nil {
			uintIp := utils.IPv4ToUint32(ip)
			consumer.State.AddIp(uintIp)
			// }

		case <-ctx.Done():
			return
		}
	}
}
