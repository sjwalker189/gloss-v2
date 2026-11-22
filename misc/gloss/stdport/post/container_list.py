# Post-port edits of the Gloss container/list: the sentinel root element
# is a Ref, allocated by init (lazily for a zero List).
import pathlib, sys

d = pathlib.Path(sys.argv[1])
f = d / "list.gl"
s = f.read_text()

def edit(old, new, count=1):
    global s
    if s.count(old) != count:
        sys.exit(f"list.gl: {s.count(old)} matches of {old[:60]!r}")
    s = s.replace(old, new)

edit("	root Element // sentinel list element, only &root, root.prev, and root.next are used",
     "	root Ref[Element] // sentinel list element, only root, root.prev, and root.next are used")
s = s.replace("&l.root", "l.root").replace("&e.list.root", "e.list.root")
edit("""	l.root.next = l.root
	l.root.prev = l.root""", """	if l.root == nil {
		l.root = Ref(Element())
	}
	l.root.next = l.root
	l.root.prev = l.root""")
edit("""	if l.root.next == nil {""", """	if l.root == nil || l.root.next == nil {""")
edit('''// Next returns the next list element or nil.
pub fn (e Ref[Element]) next() Ref[Element] {
	if p := e.next; e.list != nil && p != e.list.root {
		return p
	}
	return nil
}

// Prev returns the previous list element or nil.
pub fn (e Ref[Element]) prev() Ref[Element] {
	if p := e.prev; e.list != nil && p != e.list.root {
		return p
	}
	return nil
}''', '''// next returns the next list element, or None.
pub fn (e Ref[Element]) next() Option[Ref[Element]] {
	if p := e.next; e.list != nil && p != e.list.root {
		return Some(p)
	}
	return None
}

// prev returns the previous list element, or None.
pub fn (e Ref[Element]) prev() Option[Ref[Element]] {
	if p := e.prev; e.list != nil && p != e.list.root {
		return Some(p)
	}
	return None
}''')
edit('''pub fn (l Ref[List]) front() Ref[Element] {
	if l.len == 0 {
		return nil
	}
	return l.root.next
}''', '''pub fn (l Ref[List]) front() Option[Ref[Element]] {
	if l.len == 0 {
		return None
	}
	return Some(l.root.next)
}''')
edit('''// Back returns the last element of list l or nil if the list is empty.
pub fn (l Ref[List]) back() Ref[Element] {
	if l.len == 0 {
		return nil
	}
	return l.root.prev
}''', '''// back returns the last element of list l, or None if the list is empty.
pub fn (l Ref[List]) back() Option[Ref[Element]] {
	if l.len == 0 {
		return None
	}
	return Some(l.root.prev)
}

// all returns an iterator over the elements of l, front to back.
pub fn (l Ref[List]) all() iter.Seq[Ref[Element]] {
	if l.len == 0 {
		return
	}
	for e := l.root.next; e != l.root; e = e.next {
		yield e
	}
}''')
edit("other.len(), other.front(); i > 0; i, e = i-1, e.next() {", "other.len(), other.root.next; i > 0; i, e = i-1, e.next {")
edit("other.len(), other.back(); i > 0; i, e = i-1, e.prev() {", "other.len(), other.root.prev; i > 0; i, e = i-1, e.prev {")
edit("//	for e := l.Front(); e != nil; e = e.Next() {", "//	for e := range l.all() {")
edit("package list\n", "package list\n\nimport \"iter\"\n")
f.write_text(s)
