-- PostMovo: a connect link made in the app has no site to go back to, so its
-- return address may be empty. The API still limits its length.
-- rollback: safe
ALTER TABLE connect_links DROP CONSTRAINT connect_links_return_url_check;
