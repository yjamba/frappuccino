-- ENUM types
CREATE TYPE order_status AS ENUM ('pending', 'confirmed', 'preparing', 'ready', 'completed', 'cancelled');
CREATE TYPE unit_type AS ENUM ('g', 'ml', 'kg', 'l', 'pieces', 'shots');
CREATE TYPE transaction_type AS ENUM ('purchase', 'usage', 'waste', 'adjustment');
CREATE TYPE menu_category AS ENUM ('coffee', 'tea', 'pastry', 'sandwich', 'dessert', 'beverage');
CREATE TYPE staff_role AS ENUM ('trainee', 'waiter', 'barista', 'supervisor');  -- could be not used

-- Core Tables

-- Inventory table
CREATE TABLE inventory (
    ingredient_id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    quantity DECIMAL(10,2) NOT NULL DEFAULT 0,
    unit unit_type NOT NULL,
    minimum_stock DECIMAL(10,2) DEFAULT 10,
    cost_per_unit DECIMAL(8,2) DEFAULT 0,
    last_updated TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Menu items table
CREATE TABLE menu_items (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    price DECIMAL(8,2) NOT NULL,
    category menu_category NOT NULL,
    is_available BOOLEAN DEFAULT true,
    customization_options JSONB DEFAULT '{}',
    allergens TEXT[],
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Menu item ingredients table
CREATE TABLE menu_item_ingredients (
    id SERIAL PRIMARY KEY,
    menu_item_id INTEGER NOT NULL REFERENCES menu_items(id) ON DELETE CASCADE,
    ingredient_id INTEGER NOT NULL REFERENCES inventory(ingredient_id) ON DELETE CASCADE,
    quantity_needed DECIMAL(8,2) NOT NULL, UNIQUE(menu_item_id, ingredient_id)
);

-- Orders table
CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    customer_name VARCHAR(100) NOT NULL,
    status order_status DEFAULT 'pending',
    total_amount DECIMAL(10,2) DEFAULT 0,
    special_instructions JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
    );

-- Order items table
CREATE TABLE order_items (
    id SERIAL PRIMARY KEY,
    order_id INTEGER NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    menu_item_id INTEGER NOT NULL REFERENCES menu_items(id),
    quantity INTEGER NOT NULL DEFAULT 1,
    price_at_time DECIMAL(8,2) NOT NULL,
    customizations JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Order status history table
CREATE TABLE order_status_history (
    id SERIAL PRIMARY KEY,
    order_id INTEGER NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    status order_status NOT NULL,
    changed_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP, 
    notes TEXT
);

-- Price history table
CREATE TABLE price_history (
    id SERIAL PRIMARY KEY,
    menu_item_id INTEGER NOT NULL REFERENCES menu_items(id) ON DELETE CASCADE,
    price DECIMAL(8,2) NOT NULL,
    effective_date TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Inventory transactions
CREATE TABLE inventory_transactions (
    id SERIAL PRIMARY KEY,
    ingredient_id INTEGER NOT NULL REFERENCES inventory(ingredient_id) ON DELETE CASCADE,
    transaction_type transaction_type NOT NULL,
    quantity DECIMAL(10,2) NOT NULL,
    reference_id INTEGER, -- Can reference order_id or other tables
    reference_type VARCHAR(50), -- 'order', 'purchase', 'adjustment'
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Performance indexes
CREATE INDEX idx_orders_created_at ON orders(created_at);
CREATE INDEX idx_orders_status ON orders(status);
CREATE INDEX idx_orders_status_created ON orders(status, created_at);
CREATE INDEX idx_order_items_order_id ON order_items(order_id);
CREATE INDEX idx_order_items_menu_item ON order_items(menu_item_id);
CREATE INDEX idx_inventory_name ON inventory(name);
CREATE INDEX idx_menu_items_category ON menu_items(category);
CREATE INDEX idx_menu_items_available ON menu_items(is_available);

-- Full-text search index
CREATE INDEX idx_menu_items_search ON menu_items USING GIN(to_tsvector('english', name || ' ' || description));

-- trigget endexes needed?

-- Mock Data 

-- Inventory items
INSERT INTO inventory (name, quantity, unit, minimum_stock, cost_per_unit) VALUES
('Coffee Beans - Arabica', 5000, 'g', 500, 0.02),
('Coffee Beans - Robusta', 3000, 'g', 300, 0.015),
('Milk - Whole', 20000, 'ml', 2000, 0.001),
('Milk - Oat', 5000, 'ml', 500, 0.002),
('Sugar', 2000, 'g', 200, 0.001),
('Vanilla Syrup', 1500, 'ml', 200, 0.005),
('Chocolate Syrup', 1200, 'ml', 150, 0.006),
('Caramel Syrup', 1000, 'ml', 100, 0.007),
('Whipped Cream', 800, 'ml', 100, 0.008),
('Cinnamon', 500, 'g', 50, 0.01),
('Flour - All Purpose', 10000, 'g', 1000, 0.002),
('Butter', 2000, 'g', 200, 0.005),
('Eggs', 120, 'pieces', 24, 0.25),
('Blueberries', 1500, 'g', 200, 0.008),
('Chocolate Chips', 800, 'g', 100, 0.012),
('Croissant - Frozen', 50, 'pieces', 10, 1.2),
('Sandwich Bread', 40, 'pieces', 8, 0.8),
('Ham', 1000, 'g', 200, 0.015),
('Cheese - Cheddar', 800, 'g', 150, 0.018),
('Lettuce', 500, 'g', 100, 0.004);

-- Menu items
INSERT INTO menu_items (name, description, price, category, customization_options, allergens) VALUES
('Espresso', 'Strong and bold single shot of coffee', 2.50, 'coffee', '{"size_options": ["single", "double"]}', '{}'),
('Americano', 'Espresso with hot water', 3.00, 'coffee', '{"size_options": ["small", "medium", "large"]}', '{}'),
('Latte', 'Espresso with steamed milk and light foam', 4.50, 'coffee', '{"milk_options": ["whole", "oat", "almond"], "syrup_options": ["vanilla", "caramel", "chocolate"]}', '{"dairy"}'),
('Cappuccino', 'Equal parts espresso, steamed milk, and foam', 4.00, 'coffee', '{"milk_options": ["whole", "oat"], "size_options": ["small", "medium"]}', '{"dairy"}'),
('Mocha', 'Espresso with chocolate syrup and steamed milk', 5.00, 'coffee', '{"whipped_cream": true, "milk_options": ["whole", "oat"]}', '{"dairy"}'),
('Caramel Macchiato', 'Espresso with caramel syrup and steamed milk', 5.50, 'coffee', '{"extra_caramel": true, "milk_options": ["whole", "oat"]}', '{"dairy"}'),
('Green Tea', 'Premium green tea blend', 2.00, 'tea', '{"sweetener_options": ["sugar", "honey"]}', '{}'),
('Chai Latte', 'Spiced tea with steamed milk', 4.00, 'tea', '{"milk_options": ["whole", "oat"], "spice_level": ["mild", "medium", "strong"]}', '{"dairy"}'),
('Blueberry Muffin', 'Freshly baked muffin with blueberries', 3.50, 'pastry', '{"warming": true}', '{"gluten", "dairy", "eggs"}'),
('Chocolate Chip Muffin', 'Sweet muffin loaded with chocolate chips', 3.75, 'pastry', '{"warming": true}', '{"gluten", "dairy", "eggs"}'),
('Butter Croissant', 'Flaky, buttery French pastry', 2.50, 'pastry', '{"warming": true}', '{"gluten", "dairy"}'),
('Ham & Cheese Croissant', 'Butter croissant with ham and cheese', 5.50, 'sandwich', '{"warming": true}', '{"gluten", "dairy"}'),
('Club Sandwich', 'Triple-layer sandwich with ham, cheese, and lettuce', 7.00, 'sandwich', '{"bread_options": ["white", "whole_wheat"]}', '{"gluten", "dairy"}'),
('Cheesecake Slice', 'Rich and creamy New York style cheesecake', 4.50, 'dessert', '{"toppings": ["berry", "chocolate", "caramel"]}', '{"dairy", "eggs"}'),
('Hot Chocolate', 'Rich chocolate drink with whipped cream', 3.50, 'beverage', '{"whipped_cream": true, "marshmallows": true}', '{"dairy"}');

-- Menu item Ingredient
INSERT INTO menu_item_ingredients (menu_item_id, ingredient_id, quantity_needed) VALUES
-- Espresso (id: 1)
(1, 1, 18), -- Coffee beans arabica
-- Americano (id: 2)
(2, 1, 18), -- Coffee beans arabica
-- Latte (id: 3)
(3, 1, 18), -- Coffee beans arabica
(3, 3, 200), -- Whole milk
-- Cappuccino (id: 4)
(4, 1, 18), -- Coffee beans arabica
(4, 3, 150), -- Whole milk
-- Mocha (id: 5)
(5, 1, 18), -- Coffee beans arabica
(5, 3, 180), -- Whole milk
(5, 7, 20), -- Chocolate syrup
(5, 9, 30), -- Whipped cream
-- Caramel Macchiato (id: 6)
(6, 1, 18), -- Coffee beans arabica
(6, 3, 200), -- Whole milk
(6, 8, 25), -- Caramel syrup
-- Blueberry Muffin (id: 9)
(9, 11, 100), -- Flour
(9, 12, 20), -- Butter
(9, 13, 1), -- Eggs
(9, 5, 30), -- Sugar
(9, 14, 50), -- Blueberries
-- Chocolate Chip Muffin (id: 10)
(10, 11, 100), -- Flour
(10, 12, 20), -- Butter
(10, 13, 1), -- Eggs
(10, 5, 30), -- Sugar
(10, 15, 40), -- Chocolate chips
-- Butter Croissant (id: 11)
(11, 16, 1), -- Croissant frozen
-- Ham & Cheese Croissant (id: 12)
(12, 16, 1), -- Croissant frozen
(12, 18, 50), -- Ham
(12, 19, 30), -- Cheese
-- Club Sandwich (id: 13)
(13, 17, 3), -- Sandwich bread
(13, 18, 80), -- Ham
(13, 19, 40), -- Cheese
(13, 20, 20), -- Lettuce
-- Hot Chocolate (id: 15)
(15, 3, 200), -- Whole milk
(15, 7, 30), -- Chocolate syrup
(15, 9, 40); -- Whipped cream

-- Orders
INSERT INTO orders (customer_name, status, total_amount, special_instructions) VALUES
('Alice Johnson', 'completed', 9.00, '{"note": "Extra hot please"}'),
('Bob Smith', 'completed', 6.50, '{}'),
('Charlie Brown', 'pending', 15.25, '{"dietary": "lactose_free"}'),
('Diana Prince', 'completed', 8.75, '{}'),
('Eve Wilson', 'preparing', 12.50, '{"note": "Decaf please"}'),
('Frank Miller', 'completed', 4.50, '{}'),
('Grace Lee', 'ready', 11.00, '{}'),
('Henry Ford', 'completed', 7.25, '{}'),
('Ivy Chen', 'cancelled', 0.00, '{"reason": "changed mind"}'),
('Jack White', 'completed', 13.75, '{}'),
('Kelly Green', 'completed', 5.50, '{}'),
('Liam Black', 'completed', 9.25, '{}'),
('Mia Blue', 'preparing', 16.00, '{"note": "Extra shot"}'),
('Noah Gray', 'completed', 6.75, '{}'),
('Olivia Red', 'completed', 10.50, '{}');

-- Order items 
INSERT INTO order_items (order_id, menu_item_id, quantity, price_at_time) VALUES
-- Alice's order (id: 1)
(1, 3, 2, 4.50), -- 2 Lattes
-- Bob's order (id: 2)
(2, 1, 1, 2.50), -- 1 Espresso
(2, 9, 1, 3.50), -- 1 Blueberry muffin
(2, 11, 1, 2.50), -- 1 Butter croissant
-- Charlie's order (id: 3)
(3, 5, 2, 5.00), -- 2 Mochas
(3, 10, 1, 3.75), -- 1 Chocolate chip muffin
(3, 14, 1, 4.50), -- 1 Cheesecake
-- Diana's order (id: 4)
(4, 4, 1, 4.00), -- 1 Cappuccino
(4, 12, 1, 5.50), -- 1 Ham & cheese croissant
-- Eve's order (id: 5)
(5, 6, 2, 5.50), -- 2 Caramel macchiatos
(5, 13, 1, 7.00), -- 1 Club sandwich
-- Frank's order (id: 6)
(6, 2, 1, 3.00), -- 1 Americano
(6, 11, 1, 2.50), -- 1 Butter croissant
-- Grace's order (id: 7)
(7, 3, 1, 4.50), -- 1 Latte
(7, 9, 1, 3.50), -- 1 Blueberry muffin
(7, 15, 1, 3.50), -- 1 Hot chocolate
-- Henry's order (id: 8)
(8, 1, 2, 2.50), -- 2 Espressos
(8, 10, 1, 3.75), -- 1 Chocolate chip muffin
-- Jack's order (id: 10)
(10, 5, 1, 5.00), -- 1 Mocha
(10, 12, 1, 5.50), -- 1 Ham & cheese croissant
(10, 14, 1, 4.50), -- 1 Cheesecake
-- Kelly's order (id: 11)
(11, 8, 1, 4.00), -- 1 Chai latte
(11, 11, 1, 2.50), -- 1 Butter croissant
-- Liam's order (id: 12)
(12, 6, 1, 5.50), -- 1 Caramel macchiato
(12, 9, 1, 3.75), -- 1 Blueberry muffin
-- Mia's order (id: 13)
(13, 3, 2, 4.50), -- 2 Lattes
(13, 13, 1, 7.00), -- 1 Club sandwich
-- Noah's order (id: 14)
(14, 4, 1, 4.00), -- 1 Cappuccino
(14, 10, 1, 3.75), -- 1 Chocolate chip muffin
-- Olivia's order (id: 15)
(15, 5, 2, 5.00); -- 2 Mochas

-- Order status history
INSERT INTO order_status_history (order_id, status, notes) VALUES
(1, 'pending', 'Order received'),
(1, 'confirmed', 'Payment processed'),
(1, 'preparing', 'Started preparation'),
(1, 'ready', 'Order ready for pickup'),
(1, 'completed', 'Order picked up'),
(2, 'pending', 'Order received'),
(2, 'confirmed', 'Payment processed'),
(2, 'preparing', 'Started preparation'),
(2, 'ready', 'Order ready'),
(2, 'completed', 'Order completed'),
(3, 'pending', 'Order received'),
(4, 'pending', 'Order received'),
(4, 'confirmed', 'Payment processed'),
(4, 'preparing', 'Started preparation'),
(4, 'ready', 'Order ready'),
(4, 'completed', 'Order delivered'),
(5, 'pending', 'Order received'),
(5, 'confirmed', 'Payment processed'),
(5, 'preparing', 'Currently being prepared');

-- Price history
INSERT INTO price_history (menu_item_id, price, effective_date) VALUES
(1, 2.25, '2024-01-01 00:00:00+00'),
(1, 2.50, '2024-06-01 00:00:00+00'),
(3, 4.25, '2024-01-01 00:00:00+00'),
(3, 4.50, '2024-03-01 00:00:00+00'),
(5, 4.75, '2024-01-01 00:00:00+00'),
(5, 5.00, '2024-04-01 00:00:00+00'),
(9, 3.25, '2024-01-01 00:00:00+00'),
(9, 3.50, '2024-05-01 00:00:00+00');

-- Inventory transactions
INSERT INTO inventory_transactions (ingredient_id, transaction_type, quantity, reference_id, reference_type, notes) VALUES
(1, 'usage', -36, 1, 'order', 'Used for 2 lattes'),
(3, 'usage', -400, 1, 'order', 'Used for 2 lattes'),
(1, 'usage', -18, 2, 'order', 'Used for espresso'),
(11, 'usage', -100, 2, 'order', 'Used for blueberry muffin'),
(14, 'usage', -50, 2, 'order', 'Used for blueberry muffin'),
(1, 'purchase', 2000, NULL, 'purchase', 'Weekly coffee bean delivery'),
(3, 'purchase', 10000, NULL, 'purchase', 'Weekly milk delivery'),
(1, 'usage', -36, 3, 'order', 'Used for 2 mochas'),
(7, 'usage', -40, 3, 'order', 'Used for chocolate syrup in mochas'),
(1, 'adjustment', -50, NULL, 'adjustment', 'Spoilage adjustment');






