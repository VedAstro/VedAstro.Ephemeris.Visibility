// Run one scenario with the VedAstro Node.js SDK.
process.env.VEDASTRO_DISABLE_AUTO_UPDATE = '1';
const { call, SetTimeout } = require('vedastro');
const { method, scenarios } = require('./scenarios.json');

async function main() {
  const name = process.argv[2];
  if (!Object.hasOwn(scenarios, name)) {
    throw new Error('Choose a scenario: ' + Object.keys(scenarios).join(', '));
  }
  const { parameters, show } = scenarios[name];
  SetTimeout(30000);
  const result = await call(method, parameters);
  const excerpt = Object.fromEntries(show.filter(field => Object.hasOwn(result, field))
    .map(field => [field, result[field]]));
  console.log(JSON.stringify(excerpt, null, 2));
}

main().catch(error => {
  console.error(error.message);
  process.exitCode = 1;
});
