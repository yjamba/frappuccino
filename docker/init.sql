-- ENUM types
CREATE TYPE order_status AS ENUM ('pending', 'confirmed', 'preparing', 'ready', 'completed', 'cancelled');
CREATE TYPE unit_type AS ENUM ('g', 'ml', 'kg', 'l', 'pieces', 'shots');
CREATE TYPE transaction_type AS ENUM ('purchase', 'usage', 'waste', 'adjustment');
CREATE TYPE menu_category AS ENUM ('coffee', 'tea', 'pastry', 'sandwich', 'dessert', 'beverage');
CREATE TYPE staff_role AS ENUM ('trainee', 'waiter', 'barista', 'supervisor');  -- could be not used

-- Core Tables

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


