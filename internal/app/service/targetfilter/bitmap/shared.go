package targetfilter

import (
	"ad-network/demand/internal/domain"

	"github.com/RoaringBitmap/roaring"
)

// sharedTargetBitmaps — таргеты, которые считает каждый формат.
type sharedTargetBitmaps struct {
	campaigns     *roaring.Bitmap
	country       *dimensionBitmaps
	isp           *dimensionBitmaps
	carrier       *dimensionBitmaps
	isMobile      *dimensionBitmaps
	os            *dimensionBitmaps
	osVersion     *dimensionBitmaps
	client        *dimensionBitmaps
	deviceType    *dimensionBitmaps
	deviceModel   *dimensionBitmaps
	deviceLang    *dimensionBitmaps
	isIPv6        *dimensionBitmaps
	isInApp       *dimensionBitmaps
	clientVersion *dimensionBitmaps
}

func newSharedTargetBitmaps() sharedTargetBitmaps {
	return sharedTargetBitmaps{
		campaigns:     roaring.New(),
		country:       newDimensionBitmaps(),
		isp:           newDimensionBitmaps(),
		carrier:       newDimensionBitmaps(),
		isMobile:      newDimensionBitmaps(),
		os:            newDimensionBitmaps(),
		osVersion:     newDimensionBitmaps(),
		client:        newDimensionBitmaps(),
		deviceType:    newDimensionBitmaps(),
		deviceModel:   newDimensionBitmaps(),
		deviceLang:    newDimensionBitmaps(),
		isIPv6:        newDimensionBitmaps(),
		isInApp:       newDimensionBitmaps(),
		clientVersion: newDimensionBitmaps(),
	}
}

func (s *sharedTargetBitmaps) add(t domain.CampaignTarget) bool {
	var d *dimensionBitmaps
	switch t.Dimension {
	case "country":
		d = s.country
	case "isp":
		d = s.isp
	case "carrier":
		d = s.carrier
	case "is_mobile_network":
		d = s.isMobile
	case "os":
		d = s.os
	case "os_version":
		d = s.osVersion
	case "client":
		d = s.client
	case "device_type":
		d = s.deviceType
	case "device_model":
		d = s.deviceModel
	case "device_lang":
		d = s.deviceLang
	case "is_ipv6":
		d = s.isIPv6
	case "is_in_app":
		d = s.isInApp
	case "client_version":
		d = s.clientVersion
	default:
		return false
	}
	d.add(t.TargetFlag, t.IsExclude, t.BitID)
	return true
}

func (s *sharedTargetBitmaps) finish() {
	s.country.finish(s.campaigns)
	s.isp.finish(s.campaigns)
	s.carrier.finish(s.campaigns)
	s.isMobile.finish(s.campaigns)
	s.os.finish(s.campaigns)
	s.osVersion.finish(s.campaigns)
	s.client.finish(s.campaigns)
	s.deviceType.finish(s.campaigns)
	s.deviceModel.finish(s.campaigns)
	s.deviceLang.finish(s.campaigns)
	s.isIPv6.finish(s.campaigns)
	s.isInApp.finish(s.campaigns)
	s.clientVersion.finish(s.campaigns)
}

func (s *sharedTargetBitmaps) bitmaps(r domain.BidRequestFacts) []*roaring.Bitmap {
	return []*roaring.Bitmap{
		s.country.getID(r.Country),
		s.isp.getID(r.ISP),
		s.carrier.getID(r.Carrier),
		s.isMobile.getBool(r.IsMobileNetwork),
		s.os.getID(r.OS),
		s.osVersion.getID(r.OSVersion),
		s.client.getID(r.Client),
		s.deviceType.getID(r.DeviceType),
		s.deviceModel.getID(r.DeviceModel),
		s.deviceLang.getID(r.DeviceLang),
		s.isIPv6.getBool(r.IsIPv6),
		s.isInApp.getBool(r.IsInApp),
		s.clientVersion.getID(r.ClientVersion),
	}
}
