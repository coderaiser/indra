package types

type Stores struct {
	values map[string]any
	order  map[string][]string
	lists  map[string][]any
	paths  map[string][]Path
}

func NewStores() *Stores {
	return &Stores{
		values: map[string]any{},
		order:  map[string][]string{},
		lists:  map[string][]any{},
		paths:  map[string][]Path{},
	}
}

func (s *Stores) Store(key string, value any) {
	s.Upstore(key, func(any) any { return value })
}

func (s *Stores) Upstore(key string, update func(old any) any) {
	s.values[key] = update(s.values[key])
}

func (s *Stores) Get(key string) (any, bool) {
	value, ok := s.values[key]
	return value, ok
}

func (s *Stores) Push(key string, value any) {
	s.lists[key] = append(s.lists[key], value)
}

func (s *Stores) List(key string) []any {
	return s.lists[key]
}

func (s *Stores) Uplist(group, key string, values ...any) {
	name := group + "\x00" + key
	if _, ok := s.lists[name]; !ok {
		s.order[group] = append(s.order[group], key)
		s.lists[name] = []any{}
	}
	s.Push(name, nil)
	s.lists[name] = append(s.lists[name][:len(s.lists[name])-1], values...)
}

func (s *Stores) Keys(group string) []string {
	return s.order[group]
}

func (s *Stores) Entry(group, key string) []any {
	return s.lists[group+"\x00"+key]
}

func (s *Stores) PushPath(key string, path Path) {
	s.paths[key] = append(s.paths[key], path)
}

func (s *Stores) Paths(key string) []Path {
	return s.paths[key]
}
