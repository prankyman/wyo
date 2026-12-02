import type { components } from '$lib/api/wyo-api';

/** One place whose stock wyo reads: a warehouse of one account, the marketplace's own or the seller's (`GET /api/v1/stock/places`). */
export type TStockPlace = components['schemas']['StockPlace'];
export type TStockPlaceList = components['schemas']['StockPlaceList'];
/** One kind of number a place may give: «Доступно», «В резерве», «Всего», «Едет к покупателям», «Едет обратно». */
export type TStockColumn = components['schemas']['StockColumn'];
/** One product's numbers in one place; a number the marketplace does not give is absent, never zero. */
export type TStockNumbers = components['schemas']['StockNumbers'];
/** A number the marketplace named in its own words, with the words. */
export type TStockWord = components['schemas']['StockWord'];
/** One marketplace product: what the marketplace keeps one stock number for. */
export type TStockProduct = components['schemas']['StockProduct'];
export type TStockPlaceProducts = components['schemas']['StockPlaceProducts'];
export type TStockPlaceRow = components['schemas']['StockPlaceRow'];
/** A place with one product's numbers in it. */
export type TStockPlacedNumbers = components['schemas']['StockPlacedNumbers'];
/** One product found in several places, as the matching rule joined the marketplace products. */
export type TStockMatchedProduct = components['schemas']['StockMatchedProduct'];
export type TStockProductList = components['schemas']['StockProductList'];
