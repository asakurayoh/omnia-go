/** Suggests the short name of a space from its name, in the form that `ShortNamePattern` of `models/space.go` accepts. */
export function suggestShortName(name: string) {
    return name
        .toLowerCase()
        .replaceAll('œ', 'oe')
        .replaceAll('æ', 'ae')
        .normalize('NFD')
        .replace(/[^a-z0-9\s-]/g, '')
        .replace(/[\s-]+/g, '-')
        .slice(0, 63)
        .replace(/^-|-$/g, '');
}
