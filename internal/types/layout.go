package types

// Layout assigns offsets to the fields of a struct or union and marks it
// complete.
func (t *Type) Layout() {
	var off, maxSize, align int64 = 0, 0, 1
	for _, f := range t.Fields {
		a := f.Type.Align()
		if a > align {
			align = a
		}
		sz := f.Type.Size()
		if t.Kind == Union {
			f.Off = 0
			if sz > maxSize {
				maxSize = sz
			}
			continue
		}
		off = AlignUp(off, a)
		f.Off = off
		off += sz
	}
	if t.Kind == Union {
		off = maxSize
	}
	t.align = align
	t.size = AlignUp(off, align)
	t.Complete = true
}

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
