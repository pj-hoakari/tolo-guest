UPDATE guest_settings
SET page_compositions = (
    SELECT jsonb_agg(
        jsonb_set(composition, '{components}', (composition->'components') - 'guide_map')
        ORDER BY ordinality
    )
    FROM jsonb_array_elements(page_compositions) WITH ORDINALITY AS compositions(composition, ordinality)
)
WHERE jsonb_array_length(page_compositions) > 0;

ALTER TABLE guest_settings DROP COLUMN IF EXISTS event_page_components;
