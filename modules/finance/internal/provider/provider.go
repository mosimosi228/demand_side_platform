package provider

import "sync"

// TopUp — внешнее пополнение. На первом этапе реализаций нет.
// Админское пополнение пишет проводку само и этот интерфейс не вызывает.
type TopUp interface {
	Name() string
}

// Registry хранит будущие способы пополнения: Capitalist, Tron USDT и другие.
type Registry struct {
	mu  sync.Mutex
	all map[string]TopUp
}

// New — пустой реестр.
func New() *Registry {
	return &Registry{all: map[string]TopUp{}}
}

// Register кладёт провайдера по имени. Пустое имя и nil пропускаются.
func (r *Registry) Register(item TopUp) {
	if r == nil || item == nil || item.Name() == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.all[item.Name()] = item
}

// Get достаёт провайдера. На первом этапе реестр пустой.
func (r *Registry) Get(name string) (TopUp, bool) {
	if r == nil {
		return nil, false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.all[name]
	return item, ok
}

// Names — зарегистрированные имена, для тестов и будущего списка.
func (r *Registry) Names() []string {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.all))
	for name := range r.all {
		out = append(out, name)
	}
	return out
}
