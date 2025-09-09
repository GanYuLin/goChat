-- 添加用户个性签名字段
ALTER TABLE users ADD COLUMN bio VARCHAR(200) DEFAULT '' COMMENT '个性签名';
