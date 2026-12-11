const fastify = require('fastify')({ logger: true });

// Enable CORS for your Next.js frontend
fastify.register(require('@fastify/cors'), {
  origin: 'http://localhost:3000'
});

// Connect to PostgreSQL
fastify.register(require('@fastify/postgres'), {
  connectionString: process.env.DATABASE_URL
});

// GET all products
fastify.get('/api/products', async (req, reply) => {
  const { rows } = await fastify.pg.query(
    'SELECT * FROM products ORDER BY id ASC'
  );
  return rows;
});

// GET single product by ID
fastify.get('/api/products/:id', async (req, reply) => {
  const { rows } = await fastify.pg.query(
    'SELECT * FROM products WHERE id = $1',
    [req.params.id]
  );
  if (rows.length === 0) {
    return reply.code(404).send({ error: 'Product not found' });
  }
  return rows[0];
});

// POST create a product
fastify.post('/api/products', async (req, reply) => {
  const { name, description, price } = req.body;
  const { rows } = await fastify.pg.query(
    'INSERT INTO products (name, description, price) VALUES ($1, $2, $3) RETURNING *',
    [name, description, price]
  );
  return reply.code(201).send(rows[0]);
});

// PUT update a product
fastify.put('/api/products/:id', async (req, reply) => {
  const { name, description, price } = req.body;
  const { rows } = await fastify.pg.query(
    'UPDATE products SET name = $1, description = $2, price = $3 WHERE id = $4 RETURNING *',
    [name, description, price, req.params.id]
  );
  if (rows.length === 0) {
    return reply.code(404).send({ error: 'Product not found' });
  }
  return rows[0];
});

// DELETE a product
fastify.delete('/api/products/:id', async (req, reply) => {
  const { rowCount } = await fastify.pg.query(
    'DELETE FROM products WHERE id = $1',
    [req.params.id]
  );
  if (rowCount === 0) {
    return reply.code(404).send({ error: 'Product not found' });
  }
  return reply.code(204).send();
});

// Start server
const start = async () => {
  try {
    await fastify.listen({
      port: process.env.PORT || 5000,
      host: process.env.HOST || '0.0.0.0'
    });
  } catch (err) {
    fastify.log.error(err);
    process.exit(1);
  }
};
start();

