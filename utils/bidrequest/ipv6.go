package bidrequest

import (
	"net"

	"github.com/prebid/openrtb/v20/openrtb2"
)

// IPv6 reports whether the bid request device address is IPv6.
func IPv6(bidRequest *openrtb2.BidRequest) bool {
	if bidRequest == nil || bidRequest.Device == nil {
		return false
	}

	if bidRequest.Device.IPv6 != "" {
		return true
	}

	ip := net.ParseIP(bidRequest.Device.IP)

	return ip != nil && ip.To4() == nil
}
