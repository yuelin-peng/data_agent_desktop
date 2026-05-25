-- Migration: 002_add_message_metadata
-- Created: 2026-05-25
-- Description: Add metadata JSON column to chat_messages for storing SQL, results, pipeline state

ALTER TABLE chat_messages ADD COLUMN metadata TEXT;
