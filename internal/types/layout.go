package types

// Layout assigns offsets to the fields of a struct or union and marks it
// complete. Bit-fields are packed into units of their declared type.
func (t *Type) Layout() {
	var bit, maxSize, align int64 = 0, 0, 1 // bit is the running size in bits
	for _, f := range t.Fields {
		a := f.Type.Align()
		sz := f.Type.Size()
		if f.BitWidth > 0 || (f.BitWidth == 0 && f.Name == "" && f.Type.IsInteger() && f.Type.Size() > 0 && isBitfieldPad(f)) {
			unit := sz * 8
			w := int64(f.BitWidth)
			if t.Kind == Union {
				f.Off, f.BitOff = 0, 0
				if sz > maxSize {
					maxSize = sz
				}
				if a > align {
					align = a
				}
				continue
			}
			if w == 0 {
				bit = AlignUp(bit, unit)
				continue
			}
			if bit%unit+w > unit {
				bit = AlignUp(bit, unit)
			}
			f.Off = bit / unit * sz
			f.BitOff = int(bit % unit)
			bit += w
			if a > align {
				align = a
			}
			continue
		}
		if a > align {
			align = a
		}
		if t.Kind == Union {
			f.Off = 0
			if sz > maxSize {
				maxSize = sz
			}
			continue
		}
		off := AlignUp((bit+7)/8, a)
		f.Off = off
		bit = (off + sz) * 8
	}
	var size int64
	if t.Kind == Union {
		size = maxSize
	} else {
		size = (bit + 7) / 8
	}
	t.align = align
	t.size = AlignUp(size, align)
	t.Complete = true
}

func isBitfieldPad(f *Field) bool { return false }

// FindField looks up a member by name, searching anonymous struct and union
// members. It returns the field and its offset relative to t.
func (t *Type) FindField(name string) (*Field, int64) {
	for _, f := range t.Fields {
		if f.Name == name {
			return f, f.Off
		}
		if f.Name == "" && f.Type.IsRecord() {
			if g, off := f.Type.FindField(name); g != nil {
				return g, f.Off + off
			}
		}
	}
	return nil, 0
}
