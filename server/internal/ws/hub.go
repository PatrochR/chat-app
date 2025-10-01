package ws

type Room struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Clients map[string]*Client
}

type Hub struct {
	Rooms      map[string]*Room
	Register   chan *Client
	Unregister chan *Client
	Broadcast  chan *Message
}

func NewHub() *Hub {
	return &Hub{
		Rooms:      make(map[string]*Room),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Broadcast:  make(chan *Message, 5),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case cli := <-h.Register:
			if _, ok := h.Rooms[cli.RoomID]; ok {
				r := h.Rooms[cli.RoomID]

				if _, ok := r.Clients[cli.ID]; !ok {
					r.Clients[cli.ID] = cli
				}

			}
		case cli := <-h.Unregister:
			if _, ok := h.Rooms[cli.RoomID]; ok {
				if _, ok := h.Rooms[cli.RoomID].Clients[cli.ID]; ok {
					if len(h.Rooms[cli.RoomID].Clients) != 0 {
						h.Broadcast <- &Message{
							Content:  "user left the client",
							RoomID:   cli.RoomID,
							Username: cli.Username,
						}
					}

					delete(h.Rooms[cli.RoomID].Clients, cli.ID)
					close(cli.Message)
				}
			}

		case msg := <-h.Broadcast:
			if _, ok := h.Rooms[msg.RoomID]; ok {
				for _, c := range h.Rooms[msg.RoomID].Clients {
					c.Message <- msg
				}
			}
		}
	}
}
