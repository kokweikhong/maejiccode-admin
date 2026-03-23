### Maejiccode Admin System

- Existing client
- Domain
- Is domain under us
- Domain server
- Server
- Is server under us
- Domain expiration date
- Server expiration date

  id INT PRIMARY KEY AUTO_INCREMENT,
  domain_name VARCHAR(255) NOT NULL,
  domain_owned BOOLEAN DEFAULT FALSE,
  domain_server VARCHAR(255),
  server_name VARCHAR(255),
  server_owned BOOLEAN DEFAULT FALSE,
  domain_expiration DATE,
  server_expiration DATE
