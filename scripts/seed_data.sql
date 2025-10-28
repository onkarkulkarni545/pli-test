-- Sample data for NBF API

-- Insert Circles
INSERT INTO circles (circle_code, circle_name, status, created_at, updated_at) VALUES
('AP', 'Andhra Pradesh Circle', 'ACTIVE', NOW(), NOW()),
('TG', 'Telangana Circle', 'ACTIVE', NOW(), NOW()),
('KA', 'Karnataka Circle', 'ACTIVE', NOW(), NOW()),
('TN', 'Tamil Nadu Circle', 'ACTIVE', NOW(), NOW());

-- Insert Head Offices
INSERT INTO head_offices (ho_code, ho_name, circle_code, status, created_at, updated_at) VALUES
('HYD01', 'Hyderabad HO', 'TG', 'ACTIVE', NOW(), NOW()),
('VZG01', 'Visakhapatnam HO', 'AP', 'ACTIVE', NOW(), NOW()),
('BLR01', 'Bangalore HO', 'KA', 'ACTIVE', NOW(), NOW()),
('CHN01', 'Chennai HO', 'TN', 'ACTIVE', NOW(), NOW());

-- Insert Post Offices
INSERT INTO post_offices (po_code, po_name, ho_code, status, created_at, updated_at) VALUES
('HYD-SO-01', 'Hyderabad South SO', 'HYD01', 'ACTIVE', NOW(), NOW()),
('HYD-SO-02', 'Hyderabad North SO', 'HYD01', 'ACTIVE', NOW(), NOW()),
('VZG-SO-01', 'Visakhapatnam Main SO', 'VZG01', 'ACTIVE', NOW(), NOW()),
('BLR-SO-01', 'Bangalore GPO', 'BLR01', 'ACTIVE', NOW(), NOW()),
('CHN-SO-01', 'Chennai GPO', 'CHN01', 'ACTIVE', NOW(), NOW());

-- Insert Product Types
INSERT INTO product_types (product_type, product_name, description, status, created_at, updated_at) VALUES
('WLA', 'Whole Life Assurance', 'Whole life coverage with lifelong protection', 'ACTIVE', NOW(), NOW()),
('EA', 'Endowment Assurance', 'Traditional endowment plans with maturity benefits', 'ACTIVE', NOW(), NOW()),
('CWLA', 'Convertible Whole Life Assurance', 'Convertible whole life plans', 'ACTIVE', NOW(), NOW()),
('AEA', 'Anticipated Endowment Assurance', 'Anticipated endowment plans', 'ACTIVE', NOW(), NOW());

-- Insert Products
INSERT INTO products (product_id, product_name, product_type, description, term_range, min_sum_assured, max_sum_assured, min_age, max_age, status, created_at, updated_at) VALUES
(1001, 'Santosh - Endowment Assurance', 'EA', 'Traditional Endowment Assurance plan with maturity benefit', '10-30 years', 10000, 500000, 18, 55, 'ACTIVE', NOW(), NOW()),
(1002, 'Suraksha - Whole Life Assurance', 'WLA', 'Whole life protection plan', 'Whole Life', 10000, 1000000, 18, 65, 'ACTIVE', NOW(), NOW()),
(1003, 'Sumangal - Anticipated Endowment', 'AEA', 'Anticipated endowment with periodic returns', '15-25 years', 20000, 500000, 18, 50, 'ACTIVE', NOW(), NOW());

-- Insert Document Types
INSERT INTO document_types (doc_type_code, doc_type_name, mandatory, description, created_at, updated_at) VALUES
('AGE_PROOF', 'Age Proof Document', true, 'Birth certificate, school certificate, etc.', NOW(), NOW()),
('IDENTITY_PROOF', 'Identity Proof', true, 'Aadhaar, PAN, Passport, etc.', NOW(), NOW()),
('ADDRESS_PROOF', 'Address Proof', true, 'Utility bills, bank statements, etc.', NOW(), NOW()),
('INCOME_PROOF', 'Income Proof', true, 'Salary slips, ITR, Form 16, etc.', NOW(), NOW()),
('MEDICAL_REPORT', 'Medical Report', false, 'Medical examination reports', NOW(), NOW()),
('PHOTO', 'Photograph', true, 'Passport size photograph', NOW(), NOW());

-- Insert Approval Levels
INSERT INTO approval_levels (level_code, level_name, min_amount, max_amount, required_role, description, risk_categories, auto_approve_enabled, created_at, updated_at) VALUES
('LEVEL_1', 'Junior Approver', 0, 100000, 'APPROVER_1', 'Junior level approval for standard cases', '["LOW", "MEDIUM"]', false, NOW(), NOW()),
('LEVEL_2', 'Senior Approver', 100001, 500000, 'APPROVER_2', 'Senior level approval for medium cases', '["LOW", "MEDIUM", "HIGH"]', false, NOW(), NOW()),
('LEVEL_3', 'Manager Approval', 500001, 1000000, 'MANAGER', 'Manager level approval for high value cases', '["MEDIUM", "HIGH"]', false, NOW(), NOW()),
('LEVEL_4', 'Director Approval', 1000001, 5000000, 'DIRECTOR', 'Director level approval for very high value cases', '["HIGH"]', false, NOW(), NOW());