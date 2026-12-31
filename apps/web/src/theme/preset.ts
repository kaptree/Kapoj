import { definePreset } from '@primeuix/themes'
import Aura from '@primeuix/themes/aura'

/**
 * kapOJ's PrimeVue preset.
 *
 * The palette follows the dark-first tech design system: indigo-blue for brand
 * and interaction, slate surfaces, 8–12 px radii and a visible focus ring. The
 * matching CSS custom properties live in `src/styles/tokens.css`; keep both
 * files in sync when a design token changes.
 */
export const KapojPreset = definePreset(Aura, {
  semantic: {
    primary: {
      50: '#eff6ff',
      100: '#dbeafe',
      200: '#bfdbfe',
      300: '#93c5fd',
      400: '#5b8cff',
      500: '#4a7cf0',
      600: '#3b6fe8',
      700: '#2563eb',
      800: '#1e4fc0',
      900: '#1e40af',
      950: '#172f7a',
    },
    focusRing: {
      width: '2px',
      style: 'solid',
      color: '{primary.color}',
      offset: '2px',
      shadow: 'none',
    },
    colorScheme: {
      light: {
        surface: {
          0: '#ffffff',
          50: '#f8fafc',
          100: '#f1f5f9',
          200: '#e2e8f0',
          300: '#cbd5e1',
          400: '#94a3b8',
          500: '#64748b',
          600: '#475569',
          700: '#334155',
          800: '#1e293b',
          900: '#0f172a',
          950: '#020617',
        },
        primary: {
          color: '{primary.700}',
          contrastColor: '#ffffff',
          hoverColor: '{primary.800}',
          activeColor: '{primary.900}',
        },
        text: {
          color: '#172b4d',
          hoverColor: '#0b1f3a',
          mutedColor: '#7c8da3',
          hoverMutedColor: '#5e6f86',
        },
      },
      dark: {
        surface: {
          0: '#ffffff',
          50: '#f8fafc',
          100: '#f1f5f9',
          200: '#e2e8f0',
          300: '#cbd5e1',
          400: '#94a3b8',
          500: '#64748b',
          600: '#334155',
          700: '#1e293b',
          800: '#111927',
          900: '#0c121c',
          950: '#070b12',
        },
        primary: {
          color: '{primary.400}',
          contrastColor: '#04121a',
          hoverColor: '{primary.300}',
          activeColor: '{primary.200}',
        },
        text: {
          color: '#e6edf3',
          hoverColor: '#f8fafc',
          mutedColor: '#94a3b8',
          hoverMutedColor: '#cbd5e1',
        },
      },
    },
  },
  components: {
    button: {
      root: {
        borderRadius: '8px',
        transitionDuration: '180ms',
        label: {
          fontWeight: '600',
        },
      },
    },
    card: {
      root: {
        borderRadius: '12px',
        shadow: '0 1px 2px rgb(0 0 0 / 35%)',
      },
      body: {
        padding: '1.25rem',
      },
    },
    // Form fields share the button radius and transition.
    inputtext: {
      root: {
        borderRadius: '8px',
        transitionDuration: '180ms',
      },
    },
    textarea: {
      root: {
        borderRadius: '8px',
        transitionDuration: '180ms',
      },
    },
    select: {
      root: {
        borderRadius: '8px',
        transitionDuration: '180ms',
      },
    },
    // Overlays read as a layer above the page: rounder shell, heavier title.
    dialog: {
      root: {
        borderRadius: '14px',
      },
      title: {
        fontWeight: '650',
      },
      header: {
        padding: '1.125rem 1.375rem 0.75rem',
      },
    },
    drawer: {
      title: {
        fontWeight: '650',
      },
    },
    // Small chips stay tighter than cards.
    tag: {
      root: {
        borderRadius: '6px',
        fontWeight: '600',
      },
    },
    tabs: {
      root: {
        transitionDuration: '180ms',
      },
      activeBar: {
        height: '2px',
        bottom: '-1px',
      },
    },
    // Tables: headers inherit the scheme-aware content tokens the views
    // already restyle, so only the header color and motion live here.
    datatable: {
      root: {
        transitionDuration: '180ms',
      },
      headerCell: {
        color: '{text.muted.color}',
      },
    },
    paginator: {
      root: {
        transitionDuration: '180ms',
      },
      navButton: {
        borderRadius: '8px',
      },
    },
    tooltip: {
      root: {
        borderRadius: '8px',
      },
    },
    message: {
      root: {
        borderRadius: '10px',
        transitionDuration: '180ms',
      },
    },
    toast: {
      root: {
        borderRadius: '10px',
        transitionDuration: '180ms',
      },
    },
    menu: {
      root: {
        borderRadius: '10px',
        transitionDuration: '180ms',
      },
      item: {
        borderRadius: '8px',
      },
    },
    avatar: {
      root: {
        borderRadius: '8px',
      },
    },
  },
})
