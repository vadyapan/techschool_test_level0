package cache

import (
	"container/list"
	"sync"

	log "github.com/sirupsen/logrus"
	"github.com/vadyapan/techschool_test_level0/backend/internal/domain"
)

type OrderCache struct {
	mu       sync.RWMutex
	capacity int
	ll       *list.List
	items    map[string]*list.Element
}

type entry struct {
	key   string
	order domain.Order
}

func NewOrderCache(cap int) *OrderCache {
	return &OrderCache{
		capacity: cap,
		ll:       list.New(),
		items:    make(map[string]*list.Element),
	}
}

func (oc *OrderCache) Get(key string) (domain.Order, bool) {
	oc.mu.RLock()
	defer oc.mu.RUnlock()

	if el, ok := oc.items[key]; ok {
		oc.ll.MoveToFront(el)

		log.Warnf("get order %s from Cache", key)

		return el.Value.(*entry).order, true
	}

	return domain.Order{}, false
}

func (oc *OrderCache) Set(order domain.Order) {
	oc.mu.Lock()
	defer oc.mu.Unlock()

	if el, ok := oc.items[order.OrderUID]; ok {
		oc.ll.MoveToFront(el)
		el.Value.(*entry).order = order
		return
	}

	el := oc.ll.PushFront(&entry{key: order.OrderUID, order: order})
	oc.items[order.OrderUID] = el

	if oc.ll.Len() > oc.capacity {
		oc.removeOldest()
	}
}

func (oc *OrderCache) removeOldest() {
	el := oc.ll.Back()
	if el != nil {
		oc.ll.Remove(el)
		ent := el.Value.(*entry)
		delete(oc.items, ent.key)
	}
}
