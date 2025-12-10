-- +goose Up
-- +goose StatementBegin

------------------------------------------------------------
-- 1. categories
------------------------------------------------------------
CREATE TABLE IF NOT EXISTS categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

------------------------------------------------------------
-- 2. product_types
------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_types (
    id SERIAL PRIMARY KEY,
    category_id INT NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(category_id, name)
);

------------------------------------------------------------
-- 3. attributes
------------------------------------------------------------
CREATE TABLE IF NOT EXISTS attributes (
    id SERIAL PRIMARY KEY,
    type_id INT NOT NULL REFERENCES product_types(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    data_type VARCHAR(50) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(type_id, name)
);

------------------------------------------------------------
--  products
------------------------------------------------------------
CREATE TABLE IF NOT EXISTS products (
    id SERIAL PRIMARY KEY,
    type_id INT NOT NULL REFERENCES product_types(id),

    name VARCHAR(200) NOT NULL,
    description TEXT,
    brand VARCHAR(100),
    price NUMERIC(10,2) NOT NULL,
    stock INT DEFAULT 0,
    rating NUMERIC(3,2) DEFAULT 0,

    sku VARCHAR(100),
    barcode VARCHAR(100),
    color VARCHAR(50),

    tags JSONB DEFAULT '[]',
    size TEXT[],

    attributes JSONB DEFAULT '{}'::jsonb,
    extra JSONB DEFAULT '{}'::jsonb,

    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

------------------------------------------------------------
-- 5. product_attribute_values
------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_attribute_values (
    id SERIAL PRIMARY KEY,
    product_id INT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    attribute_id INT NOT NULL REFERENCES attributes(id) ON DELETE CASCADE,
    value TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(product_id, attribute_id)
);

------------------------------------------------------------
-- 6. product_stats
------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_stats (
    product_id INT PRIMARY KEY REFERENCES products(id) ON DELETE CASCADE,
    likes INT DEFAULT 0,
    views INT DEFAULT 0,
    orders INT DEFAULT 0,
    rating NUMERIC(3,2) DEFAULT 0
);

------------------------------------------------------------
-- 7. product_reviews
------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_reviews (
    id SERIAL PRIMARY KEY,
    product_id INT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    user_id INT NOT NULL,
    rating INT CHECK (rating >= 1 AND rating <= 5),
    comment TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

------------------------------------------------------------
-- 8. product_images
------------------------------------------------------------
CREATE TABLE IF NOT EXISTS product_images (
    id SERIAL PRIMARY KEY,
    product_id INT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    image_url TEXT NOT NULL
);

------------------------------------------------------------
-- 9. Indexes (non-breaking optimization)
------------------------------------------------------------

-- Search index
CREATE INDEX IF NOT EXISTS idx_products_textsearch
ON products USING GIN (to_tsvector('english', name || ' ' || coalesce(description, '')));

-- JSONB Indexes
CREATE INDEX IF NOT EXISTS idx_products_tags ON products USING GIN (tags);
CREATE INDEX IF NOT EXISTS idx_products_attributes ON products USING GIN (attributes);
CREATE INDEX IF NOT EXISTS idx_products_extra ON products USING GIN (extra);

-- Filtering indexes
CREATE INDEX IF NOT EXISTS idx_products_type_price ON products(type_id, price);
CREATE INDEX IF NOT EXISTS idx_products_brand_price ON products(brand, price);
CREATE INDEX IF NOT EXISTS idx_products_rating ON products(rating);

-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_products_textsearch;
DROP INDEX IF EXISTS idx_products_tags;
DROP INDEX IF EXISTS idx_products_attributes;
DROP INDEX IF EXISTS idx_products_extra;
DROP INDEX IF EXISTS idx_products_type_price;
DROP INDEX IF EXISTS idx_products_brand_price;
DROP INDEX IF EXISTS idx_products_rating;

DROP TABLE IF EXISTS product_images;
DROP TABLE IF EXISTS product_reviews;
DROP TABLE IF EXISTS product_stats;
DROP TABLE IF EXISTS product_attribute_values;
DROP TABLE IF EXISTS products;
DROP TABLE IF EXISTS attributes;
DROP TABLE IF EXISTS product_types;
DROP TABLE IF EXISTS categories;

-- +goose StatementEnd
