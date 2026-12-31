import { bloodCatalogue } from './bloodCatalogue.ts';
import { cppCatalogue } from './cppCatalogue.ts';

export const clientCatalogues = { blood: bloodCatalogue, cpp: cppCatalogue };
type Catalogue = (typeof clientCatalogues)[keyof typeof clientCatalogues];
export type ClientEntry = Catalogue['entries'][number];
export type ClientGroup = Catalogue['groups'][number];
