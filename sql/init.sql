-- Smart Community Property Management Schema
CREATE TABLE communities (id BIGSERIAL PRIMARY KEY, name VARCHAR(100), address VARCHAR(512), city VARCHAR(50), total_units INT, manager_id BIGINT, created_at TIMESTAMPTZ DEFAULT NOW());
CREATE TABLE households (id BIGSERIAL PRIMARY KEY, community_id BIGINT REFERENCES communities(id), building_no VARCHAR(10), unit_no VARCHAR(10), room_no VARCHAR(10), owner_name VARCHAR(50), owner_phone VARCHAR(20), area DECIMAL(8,2));
CREATE TABLE residents (id BIGSERIAL PRIMARY KEY, household_id BIGINT REFERENCES households(id), name VARCHAR(50), phone VARCHAR(20), role VARCHAR(20) DEFAULT 'owner', face_image_url VARCHAR(512));
CREATE TABLE bills (id BIGSERIAL PRIMARY KEY, household_id BIGINT, type VARCHAR(20), amount DECIMAL(10,2), period VARCHAR(7), status VARCHAR(20) DEFAULT 'unpaid', due_date DATE, paid_at TIMESTAMPTZ);
CREATE TABLE repair_orders (id BIGSERIAL PRIMARY KEY, community_id BIGINT, household_id BIGINT, title VARCHAR(256), description TEXT, images JSONB, type VARCHAR(20), status VARCHAR(20) DEFAULT 'pending', assigned_to BIGINT, created_at TIMESTAMPTZ DEFAULT NOW(), completed_at TIMESTAMPTZ);
CREATE TABLE visitor_passes (id BIGSERIAL PRIMARY KEY, community_id BIGINT, visitor_name VARCHAR(50), visitor_phone VARCHAR(20), purpose VARCHAR(256), qr_code VARCHAR(64), valid_from TIMESTAMPTZ, valid_to TIMESTAMPTZ, status VARCHAR(20) DEFAULT 'valid');
CREATE TABLE parking_spots (id BIGSERIAL PRIMARY KEY, community_id BIGINT, spot_no VARCHAR(20), level INT, type VARCHAR(20) DEFAULT 'fixed', owner_id BIGINT, status VARCHAR(20) DEFAULT 'available');
CREATE TABLE announcements (id BIGSERIAL PRIMARY KEY, community_id BIGINT, title VARCHAR(256), content TEXT, author_id BIGINT, is_top BOOLEAN DEFAULT FALSE, created_at TIMESTAMPTZ DEFAULT NOW());
CREATE TABLE votes (id BIGSERIAL PRIMARY KEY, community_id BIGINT, title VARCHAR(256), options JSONB, end_time TIMESTAMPTZ, status VARCHAR(20) DEFAULT 'active', created_at TIMESTAMPTZ DEFAULT NOW());
CREATE TABLE vote_records (id BIGSERIAL PRIMARY KEY, vote_id BIGINT REFERENCES votes(id), household_id BIGINT, option_index INT, created_at TIMESTAMPTZ DEFAULT NOW(), UNIQUE(vote_id, household_id));
CREATE TABLE access_logs (id BIGSERIAL PRIMARY KEY, community_id BIGINT, gate_id VARCHAR(20), person_name VARCHAR(50), person_type VARCHAR(20), method VARCHAR(20), created_at TIMESTAMPTZ DEFAULT NOW());
INSERT INTO communities (name, address, city, total_units) VALUES ('Sunshine Garden', '123 Main St', 'Shanghai', 500);
