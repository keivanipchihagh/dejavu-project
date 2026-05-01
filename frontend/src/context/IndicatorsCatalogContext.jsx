import * as api from '../lib/api';
import { qk } from '../lib/queryClient';
import { normalizeIndicator } from '../lib/normalize';
import { createCatalogContext } from './createCatalogContext';

const { Provider, useHook } = createCatalogContext({
  listKey: qk.indicators(),
  listFn: api.listIndicators,
  normalizeListItem: (i) => ({
    id: i.id,
    name: i.name,
    acronym: i.acronym,
    category: i.category ?? '',
    tags: i.tags ?? [],
  }),
  detailKey: qk.indicator,
  detailFn: api.getIndicator,
  normalizeDetail: normalizeIndicator,
  listToastTitle: 'Failed to load indicators',
  detailToastTitle: (id) => `Failed to load indicator "${id}"`,
});

export const IndicatorsCatalogProvider = Provider;
export const useIndicatorsCatalog = () => useHook('useIndicatorsCatalog');
