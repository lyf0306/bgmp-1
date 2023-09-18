CREATE TABLE `users` (
     `id` int NOT NULL AUTO_INCREMENT,
     `username` varchar(100) null comment '用户名',
     `avatar` varchar(255) null comment '头像url',
     `open_id` varchar(32)      null comment '微信token',
     `role`      tinyint default 0 not null comment '身份',
     `created_at` timestamp NULL DEFAULT NULL,
     `updated_at` timestamp NULL DEFAULT NULL,
     `deleted_at` timestamp NULL DEFAULT NULL,
     constraint user_pk
         primary key (`id`)
) DEFAULT CHARSET=utf8mb4 COLLATE utf8mb4_unicode_ci;

create index Wechat
    on users (open_id);

CREATE TABLE `bgs` (
                         `id` int NOT NULL AUTO_INCREMENT,
                         `time` timestamp NULL DEFAULT NULL,
                         `value` float,
                         `type` tinyint,
                         `user_id` int NULL DEFAULT 0,
                         `created_at` timestamp NULL DEFAULT NULL,
                         `updated_at` timestamp NULL DEFAULT NULL,
                         `deleted_at` timestamp NULL DEFAULT NULL,
                         constraint bg_pk
                             primary key (`id`)
) DEFAULT CHARSET=utf8mb4 COLLATE utf8mb4_unicode_ci;

create index bg__user_id
    on bgs (user_id);

create table files
(
    id            int auto_increment
        primary key,
    sid           bigint default 0 not null,
    name          varchar(200)     null,
    size          bigint default 0 not null,
    link          varchar(250) default '' not null,
    type          varchar(200)     null comment '文件类型',
    created_at    timestamp        null,
    updated_at    timestamp        null,
    deleted_at    timestamp        null
)
    collate = utf8mb4_unicode_ci;

create index files__sid__index
    on files (sid);

create table case_histories
(
    id            int auto_increment
        primary key,
    user_id       int not NULL DEFAULT 0,
    gender        tinyint not NULL DEFAULT 0,
    age           int default 0 not null,
    height        float default 0 not null,
    weight        float default 0 not null,
    dm_type       tinyint  not NULL DEFAULT 0,
    diagnosis     int not NULL DEFAULT 0,
    note          text     null,
    created_at    timestamp        null,
    updated_at    timestamp        null,
    deleted_at    timestamp        null
)
    collate = utf8mb4_unicode_ci;

create index case__user__id__index
    on case_history (user_id);

CREATE TABLE `diets` (
                         `id` int NOT NULL AUTO_INCREMENT,
                         `pic_id` bigint DEFAULT '0',
                         `foods` text,
                         `user_id` int DEFAULT '0',
                         `created_at` timestamp NULL DEFAULT NULL,
                         `updated_at` timestamp NULL DEFAULT NULL,
                         `deleted_at` timestamp NULL DEFAULT NULL,
                         PRIMARY KEY (`id`),
                         KEY `diet__user_id` (`user_id`)
)

