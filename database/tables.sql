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


