package targetfilter

import "github.com/RoaringBitmap/roaring"

// dimensionBitmaps holds include, exclude and open campaign bits of one target dimension.
type dimensionBitmaps struct {
	include map[uint64]*roaring.Bitmap
	exclude map[uint64]*roaring.Bitmap
	open    *roaring.Bitmap
}

func newDimensionBitmaps() *dimensionBitmaps {
	return &dimensionBitmaps{
		include: make(map[uint64]*roaring.Bitmap),
		exclude: make(map[uint64]*roaring.Bitmap),
	}
}

func (d *dimensionBitmaps) add(flag uint64, exclude bool, bit uint32) {
	dst := d.include
	if exclude {
		dst = d.exclude
	}
	bm := dst[flag]
	if bm == nil {
		bm = roaring.New()
		dst[flag] = bm
	}
	bm.Add(bit)
}

func (d *dimensionBitmaps) finish(campaigns *roaring.Bitmap) {
	anyInclude := roaring.New()
	for _, inc := range d.include {
		anyInclude.Or(inc)
	}
	d.open = campaigns.Clone()
	d.open.AndNot(anyInclude)
}

func (d *dimensionBitmaps) getID(id uint64) *roaring.Bitmap {
	if id == 0 {
		return d.open.Clone()
	}
	return d.get(id)
}

func (d *dimensionBitmaps) getBool(v bool) *roaring.Bitmap {
	if v {
		return d.get(1)
	}
	return d.get(0)
}

func (d *dimensionBitmaps) get(flag uint64) *roaring.Bitmap {
	matched := d.open.Clone()
	if inc := d.include[flag]; inc != nil {
		matched.Or(inc)
	}
	if ex := d.exclude[flag]; ex != nil {
		matched.AndNot(ex)
	}
	return matched
}
