-- Категория площадки не справочник и не таргет. Список IAB живёт на кампании.

DELETE FROM campaign_targets WHERE dimension = 'categories';

DROP TABLE IF EXISTS target_site_categories;
