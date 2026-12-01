package main

import (
	"sync"

	"github.com/perepalacin/internal/hub"
)

const LOBBY_HUB = "lobby"

type RoomHubs struct {
	mu   sync.Mutex
	hubs map[string]*hub.Hub
}

func initiateHubs() *RoomHubs {
	lobbyHub := hub.NewHub()
	hub := &RoomHubs{
		hubs: map[string]*hub.Hub{
			LOBBY_HUB: lobbyHub,
		},
	}
	return hub
}

func (m *RoomHubs) GetOrCreate(roomId string) *hub.Hub {
	m.mu.Lock()
	defer m.mu.Unlock()

	if h, ok := m.hubs[roomId]; ok {
		return h
	}

	h := hub.NewHub()
	m.hubs[roomId] = h
	return h
}

func (m *RoomHubs) Remove(roomId string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.hubs, roomId)
}
