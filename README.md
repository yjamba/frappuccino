# Frappuccino 

#### zhyechsha, kazhaiymb

A coffee shop management system built with Go and PostgreSQL. This project is a modernized version of the hot-coffee project, migrated from JSON-based storage to a robust PostgreSQL database.

## Architecture

The project follows a clean layered architecture:

```
frappuccino/
├── cmd/
│   └── main.go                     # Application entry point
├── internal/
│   └── dal/                 # Data access layer
│       ├── order_repository.go     # Order data access
│       ├── menu_repository.go      # Menu data access
│       ├── inventory_repository.go # Inventory data access
│       └── report_repository.go    # Reporting data access
│   ├── db/                         # Database layer
│   │   ├── connection.go           # Database connection setup
│   │   └── transaction.go          # Transaction management
│   ├── handler/                    # HTTP request handlers
│   │   ├── order_handler.go        # Order management endpoints
│   │   ├── menu_handler.go         # Menu item endpoints
│   │   ├── inventory_handler.go    # Inventory management
│   │   ├── report_handler.go       # Analytics and reporting
│   │   └── batch_handler.go        # Batch processing
│   ├── models/                     # Data models
│   │   ├── order.go                # Order-related models
│   │   ├── menu_item.go            # Menu item models
│   │   ├── inventory.go            # Inventory models
│   │   └── reports.go              # Report response models
│   ├── routes/ 
│   │   └── routes.go 
│   ├── service/                    # Business logic layer
│   │   ├── order_service.go        # Order business logic
│   │   ├── menu_service.go         # Menu business logic
│   │   ├── inventory_service.go    # Inventory business logic
│   │   ├── report_service.go       # Reporting logic
│   │   └── search_service.go       # Search functionality
├── pkg/                            # Shared utilities
│   ├── logger/                     # Logging configuration
│   │   ├── colors.go        
│   │   ├── logger.go         
│   │   ├── prettyHandler.go    
│   └── validator/                  # Input validation
│       └── validator.go
├── ERD.png                         # Entity Relationship Diagram
├── Dockerfile                      # Docker container configuration
├── docker-compose.yml              # Multi-container setup
├── init.sql                        # Database schema and seed data
├── go.mod                          # Go module dependencies
├── go.sum      
└── README.md                    
```

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Go 1.21+ (for development)

### Running the Application

1. Clone the repository
2. Navigate to the project root
3. Start the application:

```bash
docker compose up
```

The API will be available at `http://localhost:8080`

### Database Connection Details

- **Host**: db (within Docker network)
- **Port**: 5432
- **User**: latte
- **Password**: latte
- **Database**: frappuccino

## Database Schema

The application uses PostgreSQL with advanced features:

### Tables

- **orders** - Main order information with timestamps
- **order_items** - Individual items within orders
- **menu_items** - Available products with JSONB attributes
- **menu_item_ingredients** - Recipe management
- **inventory** - Stock tracking with various units
- **order_status_history** - Order lifecycle tracking
- **price_history** - Historical pricing data
- **inventory_transactions** - Stock movement records

### Advanced PostgreSQL Features Used

- **JSONB** - Flexible menu item attributes and customizations
- **Arrays** - Tags, categories, and allergen information
- **ENUMs** - Order status, units, payment methods
- **Timestamps with timezone** - Proper time tracking
- **Full-text search** - Advanced search capabilities
- **Indexes** - Optimized query performance

## API Endpoints

### Orders Management

- `POST /orders` - Create a new order
- `GET /orders` - Get all orders
- `GET /orders/{id}` - Get specific order
- `PUT /orders/{id}` - Update order
- `DELETE /orders/{id}` - Delete order
- `POST /orders/{id}/close` - Close order

### Menu Management

- `POST /menu` - Add menu item
- `GET /menu` - Get all menu items
- `GET /menu/{id}` - Get specific menu item
- `PUT /menu/{id}` - Update menu item
- `DELETE /menu/{id}` - Delete menu item

### Inventory Management

- `POST /inventory` - Add inventory item
- `GET /inventory` - Get all inventory
- `GET /inventory/{id}` - Get specific item
- `PUT /inventory/{id}` - Update inventory
- `DELETE /inventory/{id}` - Delete inventory item
- `GET /inventory/getLeftOvers` - Get leftovers with pagination

### Reports & Analytics

- `GET /reports/total-sales` - Total sales amount
- `GET /reports/popular-items` - Most popular menu items
- `GET /reports/search` - Full-text search across system
- `GET /reports/orderedItemsByPeriod` - Time-based analytics

### Batch Operations

- `POST /orders/batch-process` - Process multiple orders atomically
- `GET /orders/numberOfOrderedItems` - Item quantity analytics

## Advanced Features

### Full-Text Search

Search across orders, menu items, and customers:

```
GET /reports/search?q=chocolate&filter=menu,orders&minPrice=10
```

### Time-Based Analytics

Get order patterns by day or month:

```
GET /reports/orderedItemsByPeriod?period=day&month=october
GET /reports/orderedItemsByPeriod?period=month&year=2025
```

### Batch Processing

Process multiple orders with inventory validation:

```
POST /orders/batch-process
```

### Pagination & Sorting

Get inventory leftovers with advanced options:

```
GET /inventory/getLeftOvers?sortBy=quantity&page=1&pageSize=10
```

## Testing

The database includes comprehensive mock data:
- 10+ menu items across different categories
- 20+ inventory items with various quantities
- 30+ orders in different statuses
- Historical price and inventory data

## Development

### Code Standards

- Code must follow [gofumpt](https://github.com/mvdan/gofumpt) formatting
- Only built-in packages allowed (except PostgreSQL driver)
- Proper error handling and logging throughout

### Database Design

- ERD-first approach for schema design
- Proper normalization and relationships
- Strategic use of PostgreSQL advanced features
- Performance optimization through indexing


---
