CREATE INDEX IF NOT EXISTS idx_products_category_id
ON products (category, id DESC);
