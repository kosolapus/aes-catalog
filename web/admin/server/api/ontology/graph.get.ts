import { proxyGet } from '../../utils/proxy'

export default defineEventHandler((event) =>
  proxyGet(event, useRuntimeConfig().aesOntologyUrl, '/api/v1/ontology/graph')
)
