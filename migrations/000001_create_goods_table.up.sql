CREATE TABLE IF NOT EXISTS goods (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    price DECIMAL(10, 2) NOT NULL,
    brand VARCHAR(255) NOT NULL,
    type VARCHAR(255) NOT NULL,
    stock INTEGER NOT NULL DEFAULT 0,
    images TEXT[],
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    type_id UUID,
    brand_id UUID,
    rest INTEGER NOT NULL DEFAULT 0
);

-- Индексы для улучшения производительности
CREATE INDEX IF NOT EXISTS idx_goods_brand ON goods(brand);
CREATE INDEX IF NOT EXISTS idx_goods_type ON goods(type);
CREATE INDEX IF NOT EXISTS idx_goods_brand_id ON goods(brand_id);
CREATE INDEX IF NOT EXISTS idx_goods_type_id ON goods(type_id);