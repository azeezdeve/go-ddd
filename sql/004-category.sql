CREATE TABLE IF NOT EXISTS product_categories (
    id SERIAL PRIMARY KEY,
    code VARCHAR(256) NOT NULL UNIQUE,
    name VARCHAR(256) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_product_categories_code
    ON product_categories (code);

ALTER TABLE products
    ADD COLUMN category_id BIGINT;

ALTER TABLE products
    ADD CONSTRAINT fk_products_category
        FOREIGN KEY (category_id)
            REFERENCES product_categories(id);

INSERT INTO product_categories (code, name) VALUES
    ('clothing', 'Clothing'),
    ('shoes', 'Shoes'),
    ('accessories', 'Accessories');

UPDATE products
SET category_id = (
    SELECT id FROM product_categories WHERE code = 'clothing'
)
WHERE code IN ('PROD001', 'PROD004', 'PROD007');

UPDATE products
SET category_id = (
    SELECT id FROM product_categories WHERE code = 'shoes'
)
WHERE code IN ('PROD002', 'PROD006');

UPDATE products
SET category_id = (
    SELECT id FROM product_categories WHERE code = 'accessories'
)
WHERE code IN ('PROD003', 'PROD005', 'PROD008');
