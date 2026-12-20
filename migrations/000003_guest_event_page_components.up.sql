ALTER TABLE guest_settings ADD COLUMN IF NOT EXISTS event_page_components JSONB NOT NULL DEFAULT '[]';

UPDATE guest_settings
SET page_compositions = (
    SELECT jsonb_agg(
        CASE
            WHEN composition->'components' ? 'guide_map' THEN composition
            ELSE jsonb_set(composition, '{components}', '["guide_map"]'::jsonb || (composition->'components'))
        END
        ORDER BY ordinality
    )
    FROM jsonb_array_elements(page_compositions) WITH ORDINALITY AS compositions(composition, ordinality)
)
WHERE jsonb_array_length(page_compositions) > 0;
