package hw04lrucache

type List interface {
	Len() int
	Front() *ListItem
	Back() *ListItem
	PushFront(v interface{}) *ListItem
	PushBack(v interface{}) *ListItem
	Remove(i *ListItem)
	MoveToFront(i *ListItem)
}

type ListItem struct {
	Value interface{}
	Next  *ListItem
	Prev  *ListItem
}

type list struct {
	front, back *ListItem
	size        int
}

func NewList() List              { return &list{} }
func (l *list) Len() int         { return l.size }
func (l *list) Front() *ListItem { return l.front }
func (l *list) Back() *ListItem  { return l.back }

func (l *list) insert(i, prev, next *ListItem) *ListItem {
	i.Prev, i.Next = prev, next
	if prev == nil {
		l.front = i
	} else {
		prev.Next = i
	}
	if next == nil {
		l.back = i
	} else {
		next.Prev = i
	}
	l.size++
	return i
}
func (l *list) PushFront(v any) *ListItem { return l.insert(&ListItem{Value: v}, nil, l.front) }
func (l *list) PushBack(v any) *ListItem  { return l.insert(&ListItem{Value: v}, l.back, nil) }
func (l *list) Remove(i *ListItem) {
	if i.Prev == nil {
		l.front = i.Next
	} else {
		i.Prev.Next = i.Next
	}
	if i.Next == nil {
		l.back = i.Prev
	} else {
		i.Next.Prev = i.Prev
	}
	i.Next, i.Prev = nil, nil
	l.size--
}

func (l *list) MoveToFront(i *ListItem) {
	if i != l.front {
		l.Remove(i)
		l.insert(i, nil, l.front)
	}
}
