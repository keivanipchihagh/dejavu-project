import * as api from '../lib/api';
import { qk } from '../lib/queryClient';
import { normalizeStrategy } from '../lib/normalize';
import { createCatalogContext } from './createCatalogContext';

const { Provider, useHook } = createCatalogContext({
  listKey: qk.strategies(),
  listFn: api.listStrategies,
  normalizeListItem: (s) => ({
    id: s.id,
    name: s.name,
    acronym: s.acronym,
    category: s.category ?? '',
    tags: s.tags ?? [],
  }),
  detailKey: qk.strategy,
  detailFn: api.getStrategy,
  normalizeDetail: normalizeStrategy,
  listToastTitle: 'Failed to load strategies',
  detailToastTitle: (id) => `Failed to load strategy "${id}"`,
});

export const StrategiesCatalogProvider = Provider;
export const useStrategiesCatalog = () => useHook('useStrategiesCatalog');
