-- Seed Categories for UrbanReport
-- Run this after starting the backend for the first time

-- Insert default categories
INSERT INTO categories (id, name, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440001', 'Road', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440002', 'Trash', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440003', 'Flood', NOW(), NOW()),
('550e8400-e29b-41d4-a716-446655440004', 'Facility', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

-- Verify categories were inserted
SELECT * FROM categories;
