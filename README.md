# cinema-booking-sys
Cinema Booking system implemented in Go, to learn concurrency

**Folder architechture** : 
- ``cmd/``: 
  - **server/**: maing.go is the entry point of the golang backend
- ``internal/``: 
  - **database/**: sqlite.go has a Connect() func that creates a db connection and migrations.go creates db tables.
  - **handlers/**: http handler functions. 
  - **models/**: db models as structs.
  - **services/**: our application service layer, receives data from the handler and calls store functions to talk with db through stores.
  - **stores/**: intermediary between our service layer and our db layer.
