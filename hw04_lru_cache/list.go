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

func NewList() List {
	return new(list)
}

// Len возвращает число элементов в списке.
func (l *list) Len() int { return l.size }

// Front возвращает первый элемент списка или nil, если список пуст.
func (l *list) Front() *ListItem { return l.front }

// Back возвращает последний элемент списка или nil, если список пуст.
func (l *list) Back() *ListItem { return l.back }

// insert вставляет элемент между prev и next. На краю списка один из соседей равен nil.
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

// PushFront добавляет значение в начало списка и возвращает новый элемент.
func (l *list) PushFront(v any) *ListItem { return l.insert(&ListItem{Value: v}, nil, l.front) }

// PushBack добавляет значение в конец списка и возвращает новый элемент.
func (l *list) PushBack(v any) *ListItem { return l.insert(&ListItem{Value: v}, l.back, nil) }

// attached проверяет, связан ли элемент со списком.
func (l *list) attached(i *ListItem) bool {
	return i != nil && (i == l.front || i.Prev != nil || i.Next != nil)
}

// Remove удаляет элемент. Повторное удаление ничего не меняет.
func (l *list) Remove(i *ListItem) {
	if !l.attached(i) {
		return
	}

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

// MoveToFront перемещает указанный элемент в начало списка.
func (l *list) MoveToFront(i *ListItem) {
	if i != l.front && l.attached(i) {
		l.Remove(i)
		l.insert(i, nil, l.front)
	}
}
