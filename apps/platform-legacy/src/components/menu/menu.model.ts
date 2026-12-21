export interface MenuItem {
  name: string;
  url?: string;
  action?: string;
  children?: Array<MenuItem>;
  icon?: string;
}

export const DEFAULT_MAIN_MENU: MenuItem[] = [
  {
    name: 'About',
    children: [
      { name: 'About EPOS Platform', url: 'https://www.epos-eu.org/dataportal', icon: 'info' },
      { name: 'Open Source project', url: 'https://epos-eu.github.io/epos-open-source/', icon: 'shopping_basket' },
    ],
  },
  { name: 'Feedback', action: 'feedback', icon: 'feedback' },
  { name: 'Video Guides', action: 'videoguide', icon: 'movie' },
  { name: 'EPOS API', url: 'scalar/', icon: 'cloud' },
];
