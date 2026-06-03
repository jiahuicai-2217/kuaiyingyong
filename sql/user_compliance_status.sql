CREATE TABLE IF NOT EXISTS playlet_server.user_compliance_status (
    id bigint primary key auto_increment,
    user_id varchar(64) not null default '',
    device_id varchar(128) not null default '',
    agreement_agreed tinyint not null default 0,
    agreement_version varchar(32) not null default '',
    agreement_agreed_at datetime default null,
    teen_popup_shown tinyint not null default 0,
    teen_popup_confirmed_at datetime default null,
    teen_mode_enabled tinyint not null default 0,
    teen_password_hash varchar(255) not null default '',
    teen_mode_enabled_at datetime default null,
    teen_mode_disabled_at datetime default null,
    created_at datetime not null default current_timestamp,
    updated_at datetime not null default current_timestamp on update current_timestamp,
    unique key uk_user_device (user_id, device_id),
    key idx_user_id (user_id),
    key idx_device_id (device_id)
) comment='user compliance status';
