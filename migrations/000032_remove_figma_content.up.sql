-- Removes the 7 tips and 7 articles of 000031_figma_content (user request, 2026-12-31). Their daily
-- picks and reads go with them by cascade. The 21 activities of 000030 stay.
DELETE FROM tips WHERE id::text LIKE 'a7abb100-0000-4000-8000-00000000000_';
DELETE FROM articles WHERE id::text LIKE 'a7abb200-0000-4000-8000-00000000000_';
