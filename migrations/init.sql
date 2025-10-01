-- Types énumérés
CREATE TYPE user_role AS ENUM ('admin', 'user');
CREATE TYPE order_status AS ENUM ('paid', 'cancelled');

-- Table des utilisateurs
CREATE TABLE users (
                       id SERIAL PRIMARY KEY,
                       email VARCHAR(255) UNIQUE NOT NULL,
                       password_hash VARCHAR(255) NOT NULL,
                       role user_role DEFAULT 'user',
                       created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                       updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Table des voyages
CREATE TABLE travels (
                         id SERIAL PRIMARY KEY,
                         title VARCHAR(255) NOT NULL,
                         description TEXT,
                         price DECIMAL(10, 2) NOT NULL,
                         stock INTEGER NOT NULL DEFAULT 0,
                         is_active BOOLEAN DEFAULT true,
                         created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                         updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                         CONSTRAINT price_positive CHECK (price >= 0),
                         CONSTRAINT stock_positive CHECK (stock >= 0)
);

-- Table des commandes
CREATE TABLE orders (
                        id SERIAL PRIMARY KEY,
                        user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                        travel_id INTEGER NOT NULL REFERENCES travels(id) ON DELETE RESTRICT,
                        quantity INTEGER NOT NULL DEFAULT 1,
                        total_price DECIMAL(10, 2) NOT NULL,
                        card_last_digits VARCHAR(4),
                        status order_status DEFAULT 'paid',
                        created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                        updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                        CONSTRAINT quantity_positive CHECK (quantity > 0)
);

-- Index pour améliorer les performances
CREATE INDEX idx_orders_user_id ON orders(user_id);
CREATE INDEX idx_orders_status ON orders(status);
CREATE INDEX idx_travels_active ON travels(is_active);

-- Insérer un admin par défaut (mot de passe: admin123)
INSERT INTO users (email, password_hash, role)
VALUES ('admin@h3travel.com', '$2a$10$YourHashedPasswordHere', 'admin');