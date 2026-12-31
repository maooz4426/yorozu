-- Create "user" table
CREATE TABLE `user` (`id` char(36) NOT NULL, `name` varchar(255) NOT NULL, `email` varchar(255) NOT NULL, PRIMARY KEY (`id`), UNIQUE INDEX `idx_user_email` (`email`)) CHARSET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
