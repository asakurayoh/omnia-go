import {
    BookIcon,
    CameraIcon,
    CarIcon,
    CoinsIcon,
    Dice5Icon,
    FilmIcon,
    Gamepad2Icon,
    GemIcon,
    type LucideIcon,
    MapIcon,
    MusicIcon,
    PackageIcon,
    PaletteIcon,
    ShapesIcon,
    ShirtIcon,
    SproutIcon,
    TagIcon,
    UsersIcon,
    UtensilsIcon,
    WineIcon,
    WrenchIcon,
} from 'lucide-react';

import type { Text } from '@/lib/translate';

/** The icons that an item type can have, by the name that it stores, in the order that people choose from. */
export const typeIcons: Record<string, { icon: LucideIcon; label: Text }> = {
    shapes: { icon: ShapesIcon, label: 'Shapes' },
    book: { icon: BookIcon, label: 'Book' },
    film: { icon: FilmIcon, label: 'Film' },
    utensils: { icon: UtensilsIcon, label: 'Utensils' },
    sprout: { icon: SproutIcon, label: 'Plant' },
    dice: { icon: Dice5Icon, label: 'Die' },
    music: { icon: MusicIcon, label: 'Music' },
    gamepad: { icon: Gamepad2Icon, label: 'Gamepad' },
    car: { icon: CarIcon, label: 'Car' },
    shirt: { icon: ShirtIcon, label: 'Clothing' },
    wine: { icon: WineIcon, label: 'Wine' },
    camera: { icon: CameraIcon, label: 'Camera' },
    wrench: { icon: WrenchIcon, label: 'Tool' },
    gem: { icon: GemIcon, label: 'Gem' },
    palette: { icon: PaletteIcon, label: 'Palette' },
    map: { icon: MapIcon, label: 'Place' },
    users: { icon: UsersIcon, label: 'People' },
    coins: { icon: CoinsIcon, label: 'Coins' },
    package: { icon: PackageIcon, label: 'Box' },
    tag: { icon: TagIcon, label: 'Tag' },
};

/** The icon with this name, or the one of the shapes. */
export function typeIcon(name: string): LucideIcon {
    return (Object.hasOwn(typeIcons, name) ? typeIcons[name] : typeIcons.shapes).icon;
}
