-- Initial AI XCX admin schema.
-- This file is the canonical database structure tracked in git.
-- MySQL target: InnoDB + utf8mb4.

CREATE TABLE IF NOT EXISTS `sys_user` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `username` varchar(64) DEFAULT NULL,
  `password` varchar(255) DEFAULT NULL,
  `user_gender` varchar(8) DEFAULT NULL,
  `nickname` varchar(64) DEFAULT NULL,
  `user_phone` varchar(32) DEFAULT NULL,
  `user_email` varchar(128) DEFAULT NULL,
  `avatar` varchar(255) DEFAULT NULL,
  `points` bigint DEFAULT 0,
  `status` varchar(8) DEFAULT '1',
  `create_by` varchar(64) DEFAULT NULL,
  `update_by` varchar(64) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_sys_user_username` (`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `sys_menu` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `parent_id` bigint unsigned DEFAULT 0,
  `menu_type` varchar(8) DEFAULT '2',
  `menu_name` varchar(64) DEFAULT NULL,
  `route_name` varchar(64) DEFAULT NULL,
  `route_path` varchar(128) DEFAULT NULL,
  `component` varchar(128) DEFAULT NULL,
  `icon` varchar(64) DEFAULT NULL,
  `icon_type` varchar(8) DEFAULT '1',
  `i18n_key` varchar(64) DEFAULT NULL,
  `keep_alive` boolean DEFAULT false,
  `constant` boolean DEFAULT false,
  `order` bigint DEFAULT 0,
  `href` varchar(255) DEFAULT NULL,
  `hide_in_menu` boolean DEFAULT false,
  `active_menu` varchar(64) DEFAULT NULL,
  `multi_tab` boolean DEFAULT false,
  `fixed_index_in_tab` bigint DEFAULT NULL,
  `query` text,
  `status` varchar(8) DEFAULT '1',
  `create_by` varchar(64) DEFAULT NULL,
  `update_by` varchar(64) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_sys_menu_route_name` (`route_name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `sys_menu_button` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `menu_id` bigint unsigned DEFAULT NULL,
  `code` varchar(64) DEFAULT NULL,
  `desc` varchar(128) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_sys_menu_button_menu_id` (`menu_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `sys_role` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `role_name` varchar(64) DEFAULT NULL,
  `role_code` varchar(64) DEFAULT NULL,
  `role_desc` varchar(255) DEFAULT NULL,
  `status` varchar(8) DEFAULT '1',
  `create_by` varchar(64) DEFAULT NULL,
  `update_by` varchar(64) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_sys_role_role_code` (`role_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `sys_user_role` (
  `user_id` bigint unsigned NOT NULL,
  `role_id` bigint unsigned NOT NULL,
  PRIMARY KEY (`user_id`,`role_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `sys_role_menu` (
  `role_id` bigint unsigned NOT NULL,
  `menu_id` bigint unsigned NOT NULL,
  PRIMARY KEY (`role_id`,`menu_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `sys_role_button` (
  `role_id` bigint unsigned NOT NULL,
  `menu_id` bigint unsigned NOT NULL,
  `button_code` varchar(64) NOT NULL,
  PRIMARY KEY (`role_id`,`menu_id`,`button_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `sys_casbin_rule` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `ptype` varchar(100) DEFAULT NULL,
  `v0` varchar(100) DEFAULT NULL,
  `v1` varchar(100) DEFAULT NULL,
  `v2` varchar(100) DEFAULT NULL,
  `v3` varchar(100) DEFAULT NULL,
  `v4` varchar(100) DEFAULT NULL,
  `v5` varchar(100) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_sys_casbin_rule` (`ptype`,`v0`,`v1`,`v2`,`v3`,`v4`,`v5`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `app_user` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `openid` varchar(128) DEFAULT NULL,
  `unionid` varchar(128) DEFAULT NULL,
  `phone` varchar(32) DEFAULT NULL,
  `nickname` varchar(64) DEFAULT NULL,
  `avatar` varchar(255) DEFAULT NULL,
  `gender` varchar(8) DEFAULT NULL,
  `status` varchar(8) DEFAULT '1',
  `last_login_at` datetime(3) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_app_user_open_id` (`openid`),
  KEY `idx_app_user_union_id` (`unionid`),
  KEY `idx_app_user_phone` (`phone`),
  KEY `idx_app_user_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `app_user_auth` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `provider` varchar(32) NOT NULL,
  `provider_user_id` varchar(128) NOT NULL,
  `credential_snapshot` text,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_app_user_auth_user_id` (`user_id`),
  UNIQUE KEY `idx_app_auth_provider` (`provider`,`provider_user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `user_points_account` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `balance` bigint DEFAULT 0,
  `frozen` bigint DEFAULT 0,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_user_points_account_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `user_points_ledger` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `biz_type` varchar(32) DEFAULT NULL,
  `biz_id` varchar(64) DEFAULT NULL,
  `change_amount` bigint DEFAULT NULL,
  `balance_after` bigint DEFAULT NULL,
  `remark` varchar(255) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_user_points_ledger_user_id` (`user_id`),
  KEY `idx_user_points_ledger_biz_type` (`biz_type`),
  KEY `idx_user_points_ledger_biz_id` (`biz_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ai_tasks` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned DEFAULT NULL,
  `task_type` varchar(32) DEFAULT NULL,
  `tool_code` varchar(64) DEFAULT NULL,
  `provider_id` bigint unsigned DEFAULT NULL,
  `provider_task_id` varchar(128) DEFAULT NULL,
  `status` varchar(16) DEFAULT NULL,
  `input_params` text,
  `input_assets` text,
  `output_assets` text,
  `result_url` text,
  `cost_points` bigint DEFAULT 0,
  `progress` bigint DEFAULT 0,
  `refund_status` varchar(16) DEFAULT 'none',
  `error_msg` varchar(512) DEFAULT NULL,
  `started_at` datetime(3) DEFAULT NULL,
  `finished_at` datetime(3) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_ai_tasks_user_id` (`user_id`),
  KEY `idx_ai_tasks_task_type` (`task_type`),
  KEY `idx_ai_tasks_tool_code` (`tool_code`),
  KEY `idx_ai_tasks_provider_id` (`provider_id`),
  KEY `idx_ai_tasks_status` (`status`),
  KEY `idx_ai_tasks_refund_status` (`refund_status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ai_task_event` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `task_id` bigint unsigned NOT NULL,
  `event_type` varchar(32) NOT NULL,
  `message` varchar(255) DEFAULT NULL,
  `payload` text,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_ai_task_event_task_id` (`task_id`),
  KEY `idx_ai_task_event_event_type` (`event_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `ai_providers` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(64) DEFAULT NULL,
  `capability` varchar(32) DEFAULT NULL,
  `channel_type` varchar(16) DEFAULT NULL,
  `base_url` varchar(255) DEFAULT NULL,
  `api_key` varchar(512) DEFAULT NULL,
  `model_name` varchar(128) DEFAULT NULL,
  `timeout_ms` bigint DEFAULT 15000,
  `rate_limit_qps` double DEFAULT 0,
  `config_json` text,
  `secret_ref` varchar(128) DEFAULT NULL,
  `cost_per_call` double DEFAULT 0,
  `priority` bigint DEFAULT 0,
  `enabled` boolean DEFAULT true,
  `health_status` varchar(16) DEFAULT 'healthy',
  `recent_fail_rate` double DEFAULT 0,
  `last_test_at` datetime(3) DEFAULT NULL,
  `last_health_check` datetime(3) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_ai_providers_capability` (`capability`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `provider_call_logs` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `task_id` bigint unsigned DEFAULT NULL,
  `provider_id` bigint unsigned DEFAULT NULL,
  `request_id` varchar(64) DEFAULT NULL,
  `provider_task_id` varchar(128) DEFAULT NULL,
  `call_type` varchar(32) DEFAULT NULL,
  `result_url` text,
  `suite_index` bigint DEFAULT 0,
  `suite_total` bigint DEFAULT 0,
  `suite_key` varchar(64) DEFAULT NULL,
  `suite_label` varchar(64) DEFAULT NULL,
  `channel_type` varchar(16) DEFAULT NULL,
  `actual_cost` double DEFAULT NULL,
  `points_charged` bigint DEFAULT NULL,
  `latency_ms` bigint DEFAULT NULL,
  `success` boolean DEFAULT NULL,
  `error_code` varchar(64) DEFAULT NULL,
  `error_message` varchar(512) DEFAULT NULL,
  `input_tokens` bigint DEFAULT 0,
  `output_tokens` bigint DEFAULT 0,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_provider_call_logs_task_id` (`task_id`),
  KEY `idx_provider_call_logs_provider_id` (`provider_id`),
  KEY `idx_provider_call_logs_request_id` (`request_id`),
  KEY `idx_provider_call_logs_call_type` (`call_type`),
  KEY `idx_provider_call_logs_suite_index` (`suite_index`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `app_tool_category` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(64) NOT NULL,
  `code` varchar(64) NOT NULL,
  `sort_order` bigint DEFAULT 0,
  `enabled` boolean DEFAULT true,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_app_tool_category_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `app_tool` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `category_id` bigint unsigned DEFAULT 0,
  `category_code` varchar(64) DEFAULT NULL,
  `tool_key` varchar(64) DEFAULT NULL,
  `label` varchar(64) NOT NULL,
  `icon` varchar(32) DEFAULT NULL,
  `cover_url` varchar(255) DEFAULT NULL,
  `bg` varchar(32) DEFAULT NULL,
  `preview` varchar(32) DEFAULT NULL,
  `art` varchar(32) DEFAULT NULL,
  `url` varchar(255) DEFAULT NULL,
  `type` varchar(32) DEFAULT NULL,
  `description` varchar(255) DEFAULT NULL,
  `intro_title` varchar(128) DEFAULT NULL,
  `intro_content` text,
  `params_schema` text,
  `cost_points` bigint DEFAULT 0,
  `sort_order` bigint DEFAULT 0,
  `is_hot` boolean DEFAULT false,
  `is_new` boolean DEFAULT false,
  `is_hd` boolean DEFAULT false,
  `vip_only` boolean DEFAULT false,
  `required_member_type` varchar(32) DEFAULT NULL,
  `status` varchar(8) DEFAULT '1',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_app_tool_category_id` (`category_id`),
  KEY `idx_app_tool_category_code` (`category_code`),
  UNIQUE KEY `idx_app_tool_tool_key` (`tool_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `app_template_category` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(64) NOT NULL,
  `code` varchar(64) NOT NULL,
  `sort_order` bigint DEFAULT 0,
  `enabled` boolean DEFAULT true,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_app_template_category_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `app_template` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `category_id` bigint unsigned DEFAULT 0,
  `category_code` varchar(64) DEFAULT NULL,
  `template_key` varchar(64) DEFAULT NULL,
  `title` varchar(255) NOT NULL,
  `category` varchar(64) DEFAULT NULL,
  `tone` varchar(32) DEFAULT NULL,
  `variant` varchar(32) DEFAULT NULL,
  `cover_url` varchar(255) DEFAULT NULL,
  `preview_urls` text,
  `task_type` varchar(32) DEFAULT 'text_gen',
  `prompt_template` text,
  `material_schema` text,
  `tags` varchar(255) DEFAULT NULL,
  `is_free` boolean DEFAULT false,
  `vip_only` boolean DEFAULT false,
  `required_member_type` varchar(32) DEFAULT NULL,
  `use_count` bigint DEFAULT 0,
  `sort_order` bigint DEFAULT 0,
  `status` varchar(8) DEFAULT '1',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_app_template_category_id` (`category_id`),
  KEY `idx_app_template_category_code` (`category_code`),
  UNIQUE KEY `idx_app_template_template_key` (`template_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `app_template_usage` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `template_id` bigint unsigned NOT NULL,
  `user_id` bigint unsigned NOT NULL,
  `task_id` bigint unsigned DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_app_template_usage_template_id` (`template_id`),
  KEY `idx_app_template_usage_user_id` (`user_id`),
  KEY `idx_app_template_usage_task_id` (`task_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `vip_plan` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `plan_key` varchar(64) DEFAULT NULL,
  `name` varchar(64) NOT NULL,
  `member_type` varchar(32) DEFAULT 'basic',
  `price_cents` bigint DEFAULT 0,
  `original_price_cents` bigint DEFAULT 0,
  `duration_days` bigint DEFAULT 0,
  `points` bigint DEFAULT 0,
  `unit_label` varchar(64) DEFAULT NULL,
  `tag` varchar(64) DEFAULT NULL,
  `trial_days` bigint DEFAULT 0,
  `trial_price_cents` bigint DEFAULT 0,
  `auto_renew_price_cents` bigint DEFAULT 0,
  `benefits_json` text,
  `sort_order` bigint DEFAULT 0,
  `status` varchar(8) DEFAULT '1',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_vip_plan_plan_key` (`plan_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `vip_order` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `order_no` varchar(64) NOT NULL,
  `user_id` bigint unsigned NOT NULL,
  `plan_id` bigint unsigned NOT NULL,
  `pay_channel` varchar(32) DEFAULT NULL,
  `amount_cents` bigint DEFAULT 0,
  `status` varchar(16) DEFAULT NULL,
  `transaction_id` varchar(128) DEFAULT NULL,
  `payer_account` varchar(128) DEFAULT NULL,
  `refund_status` varchar(16) DEFAULT 'none',
  `refund_no` varchar(64) DEFAULT NULL,
  `refund_id` varchar(128) DEFAULT NULL,
  `refund_amount` bigint DEFAULT 0,
  `refund_reason` varchar(255) DEFAULT NULL,
  `paid_at` datetime(3) DEFAULT NULL,
  `refunded_at` datetime(3) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_vip_order_order_no` (`order_no`),
  KEY `idx_vip_order_user_id` (`user_id`),
  KEY `idx_vip_order_plan_id` (`plan_id`),
  KEY `idx_vip_order_status` (`status`),
  KEY `idx_vip_order_payer_account` (`payer_account`),
  KEY `idx_vip_order_refund_status` (`refund_status`),
  KEY `idx_vip_order_refund_no` (`refund_no`),
  CONSTRAINT `fk_vip_order_plan` FOREIGN KEY (`plan_id`) REFERENCES `vip_plan` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `user_membership` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `level` varchar(32) DEFAULT NULL,
  `plan_id` bigint unsigned DEFAULT NULL,
  `started_at` datetime(3) DEFAULT NULL,
  `expire_at` datetime(3) DEFAULT NULL,
  `status` varchar(16) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_user_membership_user_id` (`user_id`),
  KEY `idx_user_membership_level` (`level`),
  KEY `idx_user_membership_plan_id` (`plan_id`),
  KEY `idx_user_membership_expire_at` (`expire_at`),
  KEY `idx_user_membership_status` (`status`),
  CONSTRAINT `fk_user_membership_plan` FOREIGN KEY (`plan_id`) REFERENCES `vip_plan` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `user_asset` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `asset_type` varchar(32) DEFAULT NULL,
  `source_type` varchar(32) DEFAULT NULL,
  `source_id` bigint unsigned DEFAULT NULL,
  `title` varchar(255) DEFAULT NULL,
  `url` text,
  `thumb_url` text,
  `metadata` text,
  `visibility` varchar(16) DEFAULT 'private',
  `audit_status` varchar(16) DEFAULT 'pending',
  `audit_remark` varchar(255) DEFAULT NULL,
  `audited_at` datetime(3) DEFAULT NULL,
  `audited_by` bigint unsigned DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_user_asset_user_id` (`user_id`),
  KEY `idx_user_asset_asset_type` (`asset_type`),
  UNIQUE KEY `idx_asset_source` (`source_type`,`source_id`),
  KEY `idx_user_asset_source_type` (`source_type`),
  KEY `idx_user_asset_source_id` (`source_id`),
  KEY `idx_user_asset_audit_status` (`audit_status`),
  KEY `idx_user_asset_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `user_favorite` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `target_type` varchar(32) NOT NULL,
  `target_id` bigint unsigned NOT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_user_fav_target` (`user_id`,`target_type`,`target_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `user_feedback` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `content` text NOT NULL,
  `images` text,
  `contact` varchar(128) DEFAULT NULL,
  `status` varchar(16) DEFAULT NULL,
  `reply` text,
  `handled_by` bigint unsigned DEFAULT NULL,
  `handled_at` datetime(3) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_user_feedback_user_id` (`user_id`),
  KEY `idx_user_feedback_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `user_notification` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `type` varchar(32) NOT NULL,
  `title` varchar(128) NOT NULL,
  `content` text,
  `link` varchar(255) DEFAULT NULL,
  `source_type` varchar(32) DEFAULT NULL,
  `source_id` bigint unsigned DEFAULT NULL,
  `read_at` datetime(3) DEFAULT NULL,
  `external_channel` varchar(32) DEFAULT NULL,
  `external_status` varchar(16) DEFAULT NULL,
  `external_error` varchar(255) DEFAULT NULL,
  `external_sent_at` datetime(3) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_user_notification_user_id` (`user_id`),
  KEY `idx_user_notification_type` (`type`),
  KEY `idx_user_notification_source_type` (`source_type`),
  KEY `idx_user_notification_source_id` (`source_id`),
  KEY `idx_user_notification_read_at` (`read_at`),
  KEY `idx_user_notification_external_channel` (`external_channel`),
  KEY `idx_user_notification_external_status` (`external_status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `invite_relation` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `inviter_id` bigint unsigned NOT NULL,
  `invitee_id` bigint unsigned NOT NULL,
  `invite_code` varchar(32) NOT NULL,
  `bind_ip` varchar(64) DEFAULT NULL,
  `device_fingerprint` varchar(128) DEFAULT NULL,
  `reward_status` varchar(16) DEFAULT NULL,
  `reward_block_reason` varchar(128) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_invite_relation_inviter_id` (`inviter_id`),
  UNIQUE KEY `idx_invite_relation_invitee_id` (`invitee_id`),
  KEY `idx_invite_relation_invite_code` (`invite_code`),
  KEY `idx_invite_relation_bind_ip` (`bind_ip`),
  KEY `idx_invite_relation_device_fingerprint` (`device_fingerprint`),
  KEY `idx_invite_relation_reward_status` (`reward_status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `invite_reward_rule` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(64) NOT NULL,
  `reward_points` bigint DEFAULT 0,
  `bind_window_days` bigint DEFAULT 7,
  `daily_reward_limit` bigint DEFAULT 20,
  `daily_ip_reward_limit` bigint DEFAULT 5,
  `daily_device_reward_limit` bigint DEFAULT 3,
  `daily_payer_account_limit` bigint DEFAULT 2,
  `blocked_ips` text,
  `blocked_user_ids` text,
  `blocked_phones` text,
  `blocked_device_fingerprints` text,
  `blocked_payer_accounts` text,
  `block_same_phone` boolean DEFAULT true,
  `block_same_payer_account` boolean DEFAULT true,
  `require_inviter_paid_vip_order` boolean DEFAULT false,
  `enabled` boolean DEFAULT true,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_invite_reward_rule_name` (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `admin_audit_log` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `admin_user_id` bigint unsigned DEFAULT NULL,
  `admin_user_name` varchar(64) DEFAULT NULL,
  `action` varchar(32) DEFAULT NULL,
  `resource_type` varchar(64) DEFAULT NULL,
  `resource_id` varchar(64) DEFAULT NULL,
  `request_path` varchar(255) DEFAULT NULL,
  `request_method` varchar(16) DEFAULT NULL,
  `request_body` text,
  `ip` varchar(64) DEFAULT NULL,
  `user_agent` varchar(255) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_admin_audit_log_admin_user_id` (`admin_user_id`),
  KEY `idx_admin_audit_log_admin_user_name` (`admin_user_name`),
  KEY `idx_admin_audit_log_action` (`action`),
  KEY `idx_admin_audit_log_resource_type` (`resource_type`),
  KEY `idx_admin_audit_log_request_path` (`request_path`),
  KEY `idx_admin_audit_log_request_method` (`request_method`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `dashboard_daily_stat` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `stat_date` date NOT NULL,
  `new_users` bigint DEFAULT 0,
  `paid_orders` bigint DEFAULT 0,
  `revenue_cents` bigint DEFAULT 0,
  `gross_revenue_cents` bigint DEFAULT 0,
  `refund_cents` bigint DEFAULT 0,
  `ai_tasks` bigint DEFAULT 0,
  `ai_success_tasks` bigint DEFAULT 0,
  `ai_failed_tasks` bigint DEFAULT 0,
  `provider_cost` double DEFAULT 0,
  `avg_latency_ms` bigint DEFAULT 0,
  `feedback_new` bigint DEFAULT 0,
  `calculated_at` datetime(3) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_dashboard_daily_stat_stat_date` (`stat_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `sys_setting` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `group_key` varchar(64) DEFAULT NULL,
  `setting_key` varchar(128) DEFAULT NULL,
  `value_json` longtext,
  `encrypted` boolean DEFAULT false,
  `description` varchar(255) DEFAULT NULL,
  `updated_by` varchar(64) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_setting_key` (`group_key`,`setting_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS `sys_setting_audit` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `group_key` varchar(64) DEFAULT NULL,
  `setting_key` varchar(128) DEFAULT NULL,
  `old_value_masked` longtext,
  `new_value_masked` longtext,
  `operator_id` bigint unsigned DEFAULT NULL,
  `operator_name` varchar(64) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_sys_setting_audit_group_key` (`group_key`),
  KEY `idx_sys_setting_audit_setting_key` (`setting_key`),
  KEY `idx_sys_setting_audit_operator_id` (`operator_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
