# cinema-booking-sys
Cinema Booking system implemented in Go, to learn concurrency

## TODOS

- **Rooms**
- **Seat**
- Booking movie concurrency handling to prevent two or more users to book the same seat in the same room for a movie(for now i will not implement different hours for booking , the application will handle like they're at the same time each one of them)

**Folder architechture** : 
- ``cmd/``: 
  - **server/**: maing.go is the entry point of the golang backend
- ``internal/``: 
  - **database/**: sqlite.go has a Connect() func that creates a db connection and migrations.go creates db tables.
  - **handlers/**: http handler functions. 
  - **models/**: db models as structs.
  - **services/**: our application service layer, receives data from the handler and calls store functions to talk with db through stores.
  - **stores/**: intermediary between our service layer and our db layer.
