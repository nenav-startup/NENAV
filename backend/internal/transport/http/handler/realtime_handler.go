package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/events"
	"github.com/nenav/nenav/backend/internal/repository"
)

type client struct {
	id       string
	channels map[string]bool
	send     chan []byte
}

// RealtimeHandler manages server-sent event (SSE) connections across channels.
type RealtimeHandler struct {
	mu         sync.RWMutex
	clients    map[*client]bool
	store      repository.Store
	logger     *slog.Logger
	register   chan *client
	unregister chan *client
	broadcast  chan channelMessage
	stop       chan struct{}
}

type channelMessage struct {
	channel string
	data    []byte
}

func NewRealtimeHandler(eventBus *events.Bus, store repository.Store, logger *slog.Logger) *RealtimeHandler {
	h := &RealtimeHandler{
		clients:    make(map[*client]bool),
		store:      store,
		logger:     logger,
		register:   make(chan *client),
		unregister: make(chan *client),
		broadcast:  make(chan channelMessage, 256),
		stop:       make(chan struct{}),
	}

	go h.run()

	// Connect to domain event bus
	if eventBus != nil {
		eventBus.SubscribeAll(func(e events.Event) {
			h.HandleDomainEvent(e)
		})
	}

	return h
}

// Shutdown signals the SSE broadcast loop to terminate cleanly.
func (h *RealtimeHandler) Shutdown() {
	select {
	case <-h.stop:
	default:
		close(h.stop)
	}
}

func (h *RealtimeHandler) run() {
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case c := <-h.register:
			h.mu.Lock()
			h.clients[c] = true
			h.mu.Unlock()
			if h.logger != nil {
				h.logger.Debug("sse_client_connected", "id", c.id)
			}

		case c := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[c]; ok {
				delete(h.clients, c)
				close(c.send)
			}
			h.mu.Unlock()
			if h.logger != nil {
				h.logger.Debug("sse_client_disconnected", "id", c.id)
			}

		case msg := <-h.broadcast:
			h.mu.RLock()
			for c := range h.clients {
				// Deliver if client subscribed to this channel or to wildcard
				if c.channels[msg.channel] || c.channels["*"] || strings.HasPrefix(msg.channel, "admin:") && c.channels["admin:marketplace"] {
					select {
					case c.send <- msg.data:
					default:
						// Buffer full; skip or drop
					}
				}
			}
			h.mu.RUnlock()

		case <-heartbeat.C:
			h.mu.RLock()
			ping := []byte(": keepalive\n\n")
			for c := range h.clients {
				select {
				case c.send <- ping:
				default:
				}
			}
			h.mu.RUnlock()

		case <-h.stop:
			h.mu.Lock()
			for c := range h.clients {
				delete(h.clients, c)
				close(c.send)
			}
			h.mu.Unlock()
			return
		}
	}
}

func (h *RealtimeHandler) enqueueBroadcast(msg channelMessage) {
	select {
	case h.broadcast <- msg:
	default:
		if h.logger != nil {
			h.logger.Warn("sse_broadcast_buffer_full", "channel", msg.channel)
		}
	}
}

// HandleDomainEvent routes domain events into SSE channels.
func (h *RealtimeHandler) HandleDomainEvent(e events.Event) {
	bytes, err := json.Marshal(e)
	if err != nil {
		return
	}

	formatted := fmt.Sprintf("event: %s\nid: %s\ndata: %s\n\n", e.Type, e.ID, string(bytes))
	msg := []byte(formatted)

	// Broadcast to admin stream
	h.enqueueBroadcast(channelMessage{channel: "admin:marketplace", data: msg})

	// Route to specific entity channels
	if e.EntityType == "booking" && e.EntityID != "" {
		h.enqueueBroadcast(channelMessage{channel: "booking:" + e.EntityID, data: msg})
	}
	if e.ActorID != "" {
		h.enqueueBroadcast(channelMessage{channel: "customer:" + e.ActorID, data: msg})
		h.enqueueBroadcast(channelMessage{channel: "prof:" + e.ActorID, data: msg})
	}
}

// BroadcastManual allows direct notification dispatch to a specific channel.
func (h *RealtimeHandler) BroadcastManual(channel, eventType string, payload any) {
	evt := events.New(eventType, "system", "realtime", channel, payload)
	bytes, err := json.Marshal(evt)
	if err != nil {
		return
	}
	formatted := fmt.Sprintf("event: %s\nid: %s\ndata: %s\n\n", eventType, evt.ID, string(bytes))
	h.enqueueBroadcast(channelMessage{channel: channel, data: []byte(formatted)})
}

func (h *RealtimeHandler) isChannelAllowed(ctx context.Context, r *http.Request, ch string) bool {
	uid, role, ok := callerContext(r)
	if !ok {
		return false
	}
	if isAdminOrSupportRole(role) {
		return true
	}
	if ch == "*" || strings.HasPrefix(ch, "admin:") {
		return false
	}
	if strings.HasPrefix(ch, "customer:") {
		targetID := strings.TrimPrefix(ch, "customer:")
		return targetID == uid.String()
	}
	if strings.HasPrefix(ch, "prof:") {
		targetID := strings.TrimPrefix(ch, "prof:")
		if targetID == uid.String() {
			return true
		}
		if h.store != nil {
			if p, err := h.store.GetPROFByUserID(ctx, uid); err == nil && p.ID.String() == targetID {
				return true
			}
		}
		return false
	}
	if strings.HasPrefix(ch, "booking:") {
		bookingID, err := uuid.Parse(strings.TrimPrefix(ch, "booking:"))
		if err != nil || h.store == nil {
			return false
		}
		b, err := h.store.GetBookingByID(ctx, bookingID)
		if err != nil {
			return false
		}
		access := resolveBookingAccess(ctx, h.store, b, uid, role)
		return access.isCustomer || access.isAssignedProf
	}
	return false
}

// HandleStream handles SSE streaming requests: GET /api/v1/realtime/stream?channel=...
func (h *RealtimeHandler) HandleStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSONError(w, http.StatusInternalServerError, "Streaming unsupported")
		return
	}

	uid, role, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	channelsParam := r.URL.Query().Get("channel")
	if channelsParam == "" {
		if isAdminOrSupportRole(role) {
			channelsParam = "admin:marketplace"
		} else {
			channelsParam = "customer:" + uid.String()
		}
	}

	channelsList := strings.Split(channelsParam, ",")
	channelMap := make(map[string]bool)
	for _, ch := range channelsList {
		ch = strings.TrimSpace(ch)
		if ch == "" {
			continue
		}
		if !h.isChannelAllowed(r.Context(), r, ch) {
			writeJSONError(w, http.StatusForbidden, "forbidden: unauthorized stream channel")
			return
		}
		channelMap[ch] = true
	}

	// Clear http.Server WriteTimeout on this long-lived SSE connection
	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{})

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	// Flush initial connection confirmation
	fmt.Fprintf(w, ": connected to channels %s\n\n", channelsParam)
	flusher.Flush()

	client := &client{
		id:       fmt.Sprintf("%d", time.Now().UnixNano()),
		channels: channelMap,
		send:     make(chan []byte, 64),
	}

	select {
	case h.register <- client:
	case <-h.stop:
		return
	case <-r.Context().Done():
		return
	}
	defer func() {
		select {
		case h.unregister <- client:
		case <-h.stop:
		}
	}()

	notify := r.Context().Done()

	for {
		select {
		case <-h.stop:
			return
		case <-notify:
			return
		case data, ok := <-client.send:
			if !ok {
				return
			}
			_, err := w.Write(data)
			if err != nil {
				return
			}
			flusher.Flush()
		}
	}
}
