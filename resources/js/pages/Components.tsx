import { CopyIcon, MoreHorizontalIcon, PencilIcon, PlusIcon, Share2Icon, StarIcon, Trash2Icon } from 'lucide-react';
import { type ReactNode, useId } from 'react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import {
    Dialog,
    DialogClose,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Input } from '@/components/ui/input';
import { InputOTP, InputOTPGroup, InputOTPSeparator, InputOTPSlot } from '@/components/ui/input-otp';
import { Label } from '@/components/ui/label';
import {
    Popover,
    PopoverContent,
    PopoverDescription,
    PopoverHeader,
    PopoverTitle,
    PopoverTrigger,
} from '@/components/ui/popover';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle, SheetTrigger } from '@/components/ui/sheet';
import { Switch } from '@/components/ui/switch';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Textarea } from '@/components/ui/textarea';
import { Toggle } from '@/components/ui/toggle';
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group';
import { NavigationLayout } from '@/layouts/navigation-layout';
import { toast } from '@/lib/toast';

const kinds = [
    { value: 'text', label: 'Text' },
    { value: 'number', label: 'Number' },
];

function Section({ title, children }: { title: string; children: ReactNode }) {
    const id = useId();

    return (
        <section aria-labelledby={id} className="flex flex-col gap-4 border-t pt-6">
            <h2 id={id} className="text-lg font-medium">
                {title}
            </h2>
            {children}
        </section>
    );
}

export default function Components() {
    return (
        <NavigationLayout>
            <div className="mx-auto flex w-full max-w-2xl flex-col gap-8">
                <h1 className="text-2xl font-semibold">Components</h1>

                <Section title="Button">
                    <div className="flex flex-wrap items-center gap-2">
                        <Button>Default</Button>
                        <Button variant="outline">Outline</Button>
                        <Button variant="secondary">Secondary</Button>
                        <Button variant="ghost">Ghost</Button>
                        <Button variant="destructive">Destructive</Button>
                        <Button variant="link">Link</Button>
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                        <Button size="xs">Extra small</Button>
                        <Button size="sm">Small</Button>
                        <Button size="default">Default size</Button>
                        <Button size="lg">Large</Button>
                        <Button size="xl">Extra large</Button>
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                        <Button size="icon-xs" aria-label="Add (extra small)">
                            <PlusIcon />
                        </Button>
                        <Button size="icon-sm" aria-label="Add (small)">
                            <PlusIcon />
                        </Button>
                        <Button size="icon" aria-label="Add">
                            <PlusIcon />
                        </Button>
                        <Button size="icon-lg" aria-label="Add (large)">
                            <PlusIcon />
                        </Button>
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                        <Button>
                            <PlusIcon data-icon="inline-start" />
                            With icon
                        </Button>
                        <Button disabled>Disabled</Button>
                    </div>
                </Section>

                <Section title="Input and Label">
                    <div className="flex flex-col gap-2">
                        <Label htmlFor="name">Name</Label>
                        <Input id="name" placeholder="Vintage camera" />
                    </div>
                    <div className="group flex flex-col gap-2" data-disabled="true">
                        <Label htmlFor="reference">Reference (disabled)</Label>
                        <Input id="reference" defaultValue="REF-001" disabled />
                    </div>
                    <div className="flex flex-col gap-2">
                        <Label htmlFor="email">Email</Label>
                        <Input
                            id="email"
                            type="email"
                            defaultValue="collector@"
                            aria-invalid
                            aria-describedby="email-error"
                        />
                        <p id="email-error" className="text-sm text-destructive">
                            Enter a complete email address.
                        </p>
                    </div>
                </Section>

                <Section title="Textarea">
                    <div className="flex flex-col gap-2">
                        <Label htmlFor="notes">Notes</Label>
                        <Textarea id="notes" rows={5} />
                    </div>
                </Section>

                <Section title="Input OTP">
                    <div className="flex flex-col gap-2">
                        <Label htmlFor="code">Code</Label>
                        <InputOTP id="code" maxLength={6}>
                            <InputOTPGroup>
                                <InputOTPSlot index={0} />
                                <InputOTPSlot index={1} />
                                <InputOTPSlot index={2} />
                            </InputOTPGroup>
                            <InputOTPSeparator />
                            <InputOTPGroup>
                                <InputOTPSlot index={3} />
                                <InputOTPSlot index={4} />
                                <InputOTPSlot index={5} />
                            </InputOTPGroup>
                        </InputOTP>
                    </div>
                </Section>

                <Section title="Checkbox">
                    <Label>
                        <Checkbox defaultChecked />
                        Available
                    </Label>
                </Section>

                <Section title="Switch">
                    <Label>
                        <Switch defaultChecked />
                        Required
                    </Label>
                </Section>

                <Section title="Radio group">
                    <RadioGroup aria-label="Appearance" defaultValue="normal">
                        <Label>
                            <RadioGroupItem value="normal" />
                            Normal
                        </Label>
                        <Label>
                            <RadioGroupItem value="muted" />
                            Muted
                        </Label>
                    </RadioGroup>
                </Section>

                <Section title="Select">
                    <Select items={kinds} defaultValue="text">
                        <SelectTrigger aria-label="Kind" className="w-48">
                            <SelectValue />
                        </SelectTrigger>
                        <SelectContent alignItemWithTrigger={false}>
                            {kinds.map((kind) => (
                                <SelectItem key={kind.value} value={kind.value}>
                                    {kind.label}
                                </SelectItem>
                            ))}
                        </SelectContent>
                    </Select>
                </Section>

                <Section title="Tabs">
                    <Tabs defaultValue="definition">
                        <TabsList variant="line">
                            <TabsTrigger value="definition">Definition</TabsTrigger>
                            <TabsTrigger value="fields">Fields</TabsTrigger>
                        </TabsList>
                        <TabsContent value="definition">The name and the icon.</TabsContent>
                        <TabsContent value="fields">What to note about each item.</TabsContent>
                    </Tabs>
                </Section>

                <Section title="Card">
                    <Card>
                        <CardHeader>
                            <CardTitle>
                                <h3>Vinyl records</h3>
                            </CardTitle>
                            <CardDescription>A collection of 42 items.</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <p>The last item was added this week.</p>
                        </CardContent>
                        <CardFooter className="flex-wrap justify-end gap-2">
                            <Button variant="outline">Share</Button>
                            <Button>Open</Button>
                        </CardFooter>
                    </Card>
                </Section>

                <Section title="Dialog">
                    <Dialog>
                        <DialogTrigger render={<Button variant="outline" className="self-start" />}>
                            Open dialog
                        </DialogTrigger>
                        <DialogContent>
                            <DialogHeader>
                                <DialogTitle>Archive this collection?</DialogTitle>
                                <DialogDescription>You can restore it later.</DialogDescription>
                            </DialogHeader>
                            <DialogFooter>
                                <DialogClose render={<Button variant="outline" />}>Cancel</DialogClose>
                                <DialogClose render={<Button />}>Confirm</DialogClose>
                            </DialogFooter>
                        </DialogContent>
                    </Dialog>
                </Section>

                <Section title="Dropdown menu">
                    <DropdownMenu>
                        <DropdownMenuTrigger
                            render={
                                <Button
                                    variant="outline"
                                    size="icon"
                                    className="self-start"
                                    aria-label="Item actions"
                                />
                            }
                        >
                            <MoreHorizontalIcon />
                        </DropdownMenuTrigger>
                        <DropdownMenuContent className="w-40">
                            <DropdownMenuItem>
                                <PencilIcon />
                                Edit
                            </DropdownMenuItem>
                            <DropdownMenuItem>
                                <CopyIcon />
                                Duplicate
                            </DropdownMenuItem>
                            <DropdownMenuItem>
                                <Share2Icon />
                                Share
                            </DropdownMenuItem>
                            <DropdownMenuSeparator />
                            <DropdownMenuItem variant="destructive">
                                <Trash2Icon />
                                Delete
                            </DropdownMenuItem>
                        </DropdownMenuContent>
                    </DropdownMenu>
                </Section>

                <Section title="Popover">
                    <Popover>
                        <PopoverTrigger render={<Button variant="outline" className="self-start" />}>
                            Open popover
                        </PopoverTrigger>
                        <PopoverContent align="start">
                            <PopoverHeader>
                                <PopoverTitle>Vinyl records</PopoverTitle>
                                <PopoverDescription>42 items, the last one added this week.</PopoverDescription>
                            </PopoverHeader>
                        </PopoverContent>
                    </Popover>
                </Section>

                <Section title="Sheet">
                    <Sheet>
                        <SheetTrigger render={<Button variant="outline" className="self-start" />}>
                            Open sheet
                        </SheetTrigger>
                        <SheetContent>
                            <SheetHeader>
                                <SheetTitle>Vinyl records</SheetTitle>
                                <SheetDescription>42 items, the last one added this week.</SheetDescription>
                            </SheetHeader>
                        </SheetContent>
                    </Sheet>
                </Section>

                <Section title="Toggle and Toggle group">
                    <Toggle variant="outline" className="self-start">
                        <StarIcon data-icon="inline-start" />
                        Favorite
                    </Toggle>
                    <ToggleGroup aria-label="View" variant="outline" spacing={0} defaultValue={['grid']}>
                        <ToggleGroupItem value="grid">Grid</ToggleGroupItem>
                        <ToggleGroupItem value="list">List</ToggleGroupItem>
                    </ToggleGroup>
                </Section>

                <Section title="Notification">
                    <div className="flex flex-wrap gap-2">
                        <Button variant="outline" onClick={() => toast.success('Item saved.')}>
                            Success
                        </Button>
                        <Button variant="outline" onClick={() => toast.info('A new version is available.')}>
                            Info
                        </Button>
                        <Button variant="outline" onClick={() => toast.warning('Your storage is almost full.')}>
                            Warning
                        </Button>
                        <Button
                            variant="outline"
                            onClick={() =>
                                toast.error('The item could not be saved.', {
                                    description: 'Check your connection, then try again.',
                                })
                            }
                        >
                            Error
                        </Button>
                    </div>
                </Section>
            </div>
        </NavigationLayout>
    );
}
