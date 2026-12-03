CREATE TABLE trainers(
trainer_id INT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
trainer_name VARCHAR(100) NOT NULL,
specialty VARCHAR(100) NOT NULL);

CREATE TABLE workouts(
workout_id INT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
title VARCHAR(50) NOT NULL,
trainer_id INT NOT NULL REFERENCES trainers(trainer_id),
start_time TIMESTAMP NOT NULL,
seats INT NOT NULL CHECK (seats>0));

CREATE TABLE users(
user_id INT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
login VARCHAR(50) NOT NULL UNIQUE,
password_hash VARCHAR(100) NOT NULL,
user_name VARCHAR(100) NOT NULL,
role VARCHAR(10) NOT NULL DEFAULT 'client' CHECK (role IN ('client','admin')));

CREATE TABLE bookings(
booking_id INT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
user_id INT NOT NULL REFERENCES users(user_id),
workout_id INT NOT NULL REFERENCES workouts(workout_id) ON DELETE CASCADE,
UNIQUE (user_id, workout_id));

-- Админ регистрируется на сайте, затем в базе 
-- UPDATE users SET role = 'admin' WHERE login = 'ваш_логин';