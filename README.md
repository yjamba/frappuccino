# frappuccino

frappuccino/

├── cmd/

│   └── main.go                     # Entry point (Person 1)

├── internal/

│   ├── db/                         # Database layer

│   │   ├── connection.go           # Database connection

│   │   └── transaction.go          # Transaction management

│   ├── handler/                    # HTTP handlers

│   │   ├── order_handler.go        # Person 1

│   │   ├── menu_handler.go         # Person 2

│   │   ├── inventory_handler.go    # Person 2

│   │   ├── report_handler.go       # Person 2

│   │   └── batch_handler.go        # Person 2

│   ├── service/                    # Business logic

│   │   ├── order_service.go        # Person 1

│   │   ├── menu_service.go         # Person 2

│   │   ├── inventory_service.go    # Person 2

│   │   ├── report_service.go       # Person 2

│   │   └── search_service.go       # Person 2

│   └── repository/                 # Data access

│       ├── interfaces.go           # Person 1 - Repository interfaces

│       ├── order_repository.go     # Person 1

│       ├── menu_repository.go      # Person 2

│       ├── inventory_repository.go # Person 2

│       └── report_repository.go    # Person 2

├── models/                         # Data models (Person 1)

│   ├── order.go                    # Enhanced with DB fields

│   ├── menu_item.go               # Enhanced with DB fields

│   ├── inventory.go               # Enhanced with DB fields

│   └── reports.go                 # New report models

├── pkg/                           # Utilities

│   ├── logger/                    # Logging setup (Person 1)

│   └── validator/                 # Input validation (Person 1)

├── ERD.png                        # Entity Relationship Diagram

├── Dockerfile                     # Docker configuration for the app

├── docker-compose.yml             # SINGLE Docker Compose file (root level)

├── init.sql                       # Database schema (Person 1 + Person 2)

├── go.mod                         # Go module file

└── README.md                      # Documentation