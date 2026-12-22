\getenv password PINGDECK_PASSWORD
CREATE ROLE pingdeck_app LOGIN PASSWORD :'password';
GRANT USAGE, CREATE ON SCHEMA public TO pingdeck_app;
