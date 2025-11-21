package readers

import (
	"bufio"
	"io"
	"net/netip"
	"os"
	"strings"
)

// reader structure
type FileIpAddrReader struct {
	// reader to read the file
	r *bufio.Reader
	// true if reader reached end of file
	eof bool
}

// create reader instance or returns error if unable to open the file
func NewFileIpAddrReader(filePath string) (*FileIpAddrReader, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}

	return &FileIpAddrReader{
		r:   bufio.NewReaderSize(file, 1024*1024*10),
		eof: false,
	}, nil
}

// returns true if reached end of file
func (reader *FileIpAddrReader) EOF() bool {
	return reader.eof
}

// move reader to next line
// returns net.IP if successfull otherwise error
// updates EOF status if reached end of file
func (reader *FileIpAddrReader) Next() (netip.Addr, error) {
	line, err := reader.r.ReadString('\n')
	if err != nil {
		if err == io.EOF {
			reader.eof = true
			return netip.Addr{}, nil
		}
		return netip.Addr{}, err
	}

	line = strings.TrimSpace(line)
	ip, err := netip.ParseAddr(line)
	if err != nil {
		return netip.Addr{}, err
	}
	return ip, nil
}
