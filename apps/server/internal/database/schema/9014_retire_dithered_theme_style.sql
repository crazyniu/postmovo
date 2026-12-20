-- PostMovo fork: the Dithered style is no longer offered (owner, 2026-12-20).
-- Saved Dithered choices move to Flat in the same colour and background
-- tone. Dithered's own tone is warm and Flat's is slate, so the tone suffix
-- changes: dither-<color> becomes flat-<color>-warm, dither-<color>-slate
-- becomes flat-<color>, and dither-<color>-gray becomes flat-<color>-gray.

UPDATE workspace_theme_assignments
SET reference_id = CASE
    WHEN reference_id LIKE 'dither-%-slate' THEN 'flat-' || substring(reference_id FROM 8 FOR length(reference_id) - 13)
    WHEN reference_id LIKE 'dither-%-gray' THEN 'flat-' || substring(reference_id FROM 8)
    ELSE 'flat-' || substring(reference_id FROM 8) || '-warm'
  END,
  reference_version = 1
WHERE reference_kind = 'built_in'
  AND reference_id LIKE 'dither-%';

UPDATE organization_theme_settings
SET default_reference_id = CASE
    WHEN default_reference_id LIKE 'dither-%-slate' THEN 'flat-' || substring(default_reference_id FROM 8 FOR length(default_reference_id) - 13)
    WHEN default_reference_id LIKE 'dither-%-gray' THEN 'flat-' || substring(default_reference_id FROM 8)
    ELSE 'flat-' || substring(default_reference_id FROM 8) || '-warm'
  END,
  default_reference_version = 1
WHERE default_reference_kind = 'built_in'
  AND default_reference_id LIKE 'dither-%';
