# Frontend Structure (React)

## Overview

The frontend is built with React 18, TypeScript, and modern tooling for a performant, maintainable POS application.

## Tech Stack

| Technology | Purpose |
|------------|---------|
| React 18 | UI library |
| TypeScript | Type safety |
| Vite | Build tool |
| TailwindCSS | Styling |
| React Query (TanStack) | Data fetching & caching |
| Zustand | State management |
| React Router v6 | Routing |
| React Hook Form | Form handling |
| Zod | Validation |
| Axios | HTTP client |
| Chart.js | Charts & graphs |

## Project Structure

```
pos-frontend/
├── public/
│   ├── favicon.ico
│   ├── manifest.json
│   └── sw.js                       # Service worker for PWA
├── src/
│   ├── api/                        # API layer
│   │   ├── axios.ts                # Axios instance
│   │   ├── auth.api.ts
│   │   ├── products.api.ts
│   │   ├── sales.api.ts
│   │   ├── inventory.api.ts
│   │   ├── customers.api.ts
│   │   └── reports.api.ts
│   ├── assets/
│   │   ├── images/
│   │   └── icons/
│   ├── components/                 # Reusable components
│   │   ├── ui/                     # Base UI components
│   │   │   ├── Button/
│   │   │   │   ├── Button.tsx
│   │   │   │   ├── Button.test.tsx
│   │   │   │   └── index.ts
│   │   │   ├── Input/
│   │   │   ├── Modal/
│   │   │   ├── Table/
│   │   │   ├── Card/
│   │   │   ├── Dropdown/
│   │   │   ├── Toast/
│   │   │   └── ...
│   │   ├── layout/                 # Layout components
│   │   │   ├── MainLayout.tsx
│   │   │   ├── POSLayout.tsx
│   │   │   ├── Sidebar.tsx
│   │   │   ├── Header.tsx
│   │   │   └── Footer.tsx
│   │   └── shared/                 # Shared business components
│   │       ├── ProductCard.tsx
│   │       ├── OrderSummary.tsx
│   │       ├── PaymentModal.tsx
│   │       ├── CustomerSearch.tsx
│   │       └── ...
│   ├── features/                   # Feature modules
│   │   ├── auth/
│   │   │   ├── components/
│   │   │   │   └── LoginForm.tsx
│   │   │   ├── hooks/
│   │   │   │   └── useAuth.ts
│   │   │   ├── pages/
│   │   │   │   └── LoginPage.tsx
│   │   │   └── auth.slice.ts
│   │   ├── pos/
│   │   │   ├── components/
│   │   │   │   ├── ProductGrid.tsx
│   │   │   │   ├── Cart.tsx
│   │   │   │   ├── NumPad.tsx
│   │   │   │   └── Receipt.tsx
│   │   │   ├── hooks/
│   │   │   │   ├── useCart.ts
│   │   │   │   └── useProducts.ts
│   │   │   ├── pages/
│   │   │   │   └── POSPage.tsx
│   │   │   └── pos.slice.ts
│   │   ├── products/
│   │   │   ├── components/
│   │   │   │   ├── ProductForm.tsx
│   │   │   │   ├── ProductList.tsx
│   │   │   │   └── CategoryTree.tsx
│   │   │   ├── hooks/
│   │   │   │   └── useProducts.ts
│   │   │   └── pages/
│   │   │       ├── ProductsPage.tsx
│   │   │       └── ProductDetailPage.tsx
│   │   ├── inventory/
│   │   │   ├── components/
│   │   │   ├── hooks/
│   │   │   └── pages/
│   │   ├── customers/
│   │   │   ├── components/
│   │   │   ├── hooks/
│   │   │   └── pages/
│   │   ├── reports/
│   │   │   ├── components/
│   │   │   │   ├── SalesChart.tsx
│   │   │   │   └── ReportFilters.tsx
│   │   │   ├── hooks/
│   │   │   └── pages/
│   │   │       ├── DashboardPage.tsx
│   │   │       └── SalesReportPage.tsx
│   │   └── settings/
│   │       ├── components/
│   │       └── pages/
│   ├── hooks/                      # Global hooks
│   │   ├── useDebounce.ts
│   │   ├── useLocalStorage.ts
│   │   ├── useOnlineStatus.ts
│   │   └── usePermission.ts
│   ├── lib/                        # Utilities
│   │   ├── utils.ts
│   │   ├── formatters.ts
│   │   ├── validators.ts
│   │   └── constants.ts
│   ├── store/                      # Global state
│   │   ├── index.ts
│   │   ├── authStore.ts
│   │   ├── cartStore.ts
│   │   └── uiStore.ts
│   ├── types/                      # TypeScript types
│   │   ├── api.types.ts
│   │   ├── product.types.ts
│   │   ├── order.types.ts
│   │   ├── user.types.ts
│   │   └── ...
│   ├── styles/
│   │   └── globals.css
│   ├── App.tsx
│   ├── main.tsx
│   └── routes.tsx
├── tests/
│   ├── setup.ts
│   └── ...
├── .env.example
├── index.html
├── package.json
├── tailwind.config.js
├── tsconfig.json
├── vite.config.ts
└── README.md
```

## Core Components

### 1. API Layer

```typescript
// src/api/axios.ts
import axios, { AxiosError, InternalAxiosRequestConfig } from 'axios';
import { useAuthStore } from '@/store/authStore';

const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL || 'http://localhost:8080/v1',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Request interceptor
api.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const token = useAuthStore.getState().accessToken;
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error)
);

// Response interceptor
api.interceptors.response.use(
  (response) => response,
  async (error: AxiosError) => {
    const originalRequest = error.config;

    if (error.response?.status === 401 && originalRequest) {
      try {
        const refreshToken = useAuthStore.getState().refreshToken;
        const response = await axios.post(
          `${import.meta.env.VITE_API_URL}/auth/refresh`,
          { refresh_token: refreshToken }
        );

        const { access_token } = response.data.data;
        useAuthStore.getState().setAccessToken(access_token);

        originalRequest.headers.Authorization = `Bearer ${access_token}`;
        return api(originalRequest);
      } catch (refreshError) {
        useAuthStore.getState().logout();
        window.location.href = '/login';
      }
    }

    return Promise.reject(error);
  }
);

export default api;
```

```typescript
// src/api/sales.api.ts
import api from './axios';
import {
  CreateOrderRequest,
  Order,
  OrderListResponse,
  OrderFilter,
} from '@/types/order.types';

export const salesApi = {
  createOrder: async (data: CreateOrderRequest): Promise<Order> => {
    const response = await api.post('/sales/orders', data);
    return response.data.data;
  },

  getOrder: async (id: number): Promise<Order> => {
    const response = await api.get(`/sales/orders/${id}`);
    return response.data.data;
  },

  listOrders: async (filter: OrderFilter): Promise<OrderListResponse> => {
    const response = await api.get('/sales/orders', { params: filter });
    return response.data;
  },

  voidOrder: async (id: number, reason: string): Promise<void> => {
    await api.post(`/sales/orders/${id}/void`, { reason });
  },

  refundOrder: async (id: number, data: RefundRequest): Promise<void> => {
    await api.post(`/sales/orders/${id}/refund`, data);
  },
};
```

### 2. State Management (Zustand)

```typescript
// src/store/cartStore.ts
import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import { CartItem, Product, ProductVariant } from '@/types/product.types';

interface CartState {
  items: CartItem[];
  customerId: number | null;
  orderType: 'dine_in' | 'takeaway' | 'delivery';
  notes: string;

  // Actions
  addItem: (product: Product, variant?: ProductVariant, qty?: number) => void;
  updateItemQty: (itemId: string, qty: number) => void;
  removeItem: (itemId: string) => void;
  setItemDiscount: (itemId: string, discount: number) => void;
  setCustomer: (customerId: number | null) => void;
  setOrderType: (type: 'dine_in' | 'takeaway' | 'delivery') => void;
  setNotes: (notes: string) => void;
  clearCart: () => void;

  // Computed
  getSubtotal: () => number;
  getTaxTotal: () => number;
  getGrandTotal: () => number;
}

export const useCartStore = create<CartState>()(
  persist(
    (set, get) => ({
      items: [],
      customerId: null,
      orderType: 'dine_in',
      notes: '',

      addItem: (product, variant, qty = 1) => {
        const itemId = variant
          ? `${product.id}-${variant.id}`
          : `${product.id}`;

        set((state) => {
          const existingIndex = state.items.findIndex(
            (item) => item.id === itemId
          );

          if (existingIndex >= 0) {
            const newItems = [...state.items];
            newItems[existingIndex].qty += qty;
            return { items: newItems };
          }

          const price = variant
            ? product.basePrice + variant.priceAdjustment
            : product.basePrice;

          const newItem: CartItem = {
            id: itemId,
            productId: product.id,
            variantId: variant?.id || null,
            name: variant
              ? `${product.name} (${variant.variantName})`
              : product.name,
            qty,
            unitPrice: price,
            discountAmount: 0,
            notes: '',
          };

          return { items: [...state.items, newItem] };
        });
      },

      updateItemQty: (itemId, qty) => {
        set((state) => ({
          items: state.items.map((item) =>
            item.id === itemId ? { ...item, qty: Math.max(0, qty) } : item
          ),
        }));
      },

      removeItem: (itemId) => {
        set((state) => ({
          items: state.items.filter((item) => item.id !== itemId),
        }));
      },

      setItemDiscount: (itemId, discount) => {
        set((state) => ({
          items: state.items.map((item) =>
            item.id === itemId ? { ...item, discountAmount: discount } : item
          ),
        }));
      },

      setCustomer: (customerId) => set({ customerId }),
      setOrderType: (orderType) => set({ orderType }),
      setNotes: (notes) => set({ notes }),
      clearCart: () =>
        set({ items: [], customerId: null, orderType: 'dine_in', notes: '' }),

      getSubtotal: () => {
        return get().items.reduce(
          (sum, item) => sum + item.qty * item.unitPrice - item.discountAmount,
          0
        );
      },

      getTaxTotal: () => {
        return get().getSubtotal() * 0.11; // 11% PPN
      },

      getGrandTotal: () => {
        return get().getSubtotal() + get().getTaxTotal();
      },
    }),
    {
      name: 'cart-storage',
    }
  )
);
```

### 3. Custom Hooks with React Query

```typescript
// src/features/pos/hooks/useProducts.ts
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { productsApi } from '@/api/products.api';
import { ProductFilter } from '@/types/product.types';

export const useProducts = (filter: ProductFilter) => {
  return useQuery({
    queryKey: ['products', filter],
    queryFn: () => productsApi.listProducts(filter),
    staleTime: 5 * 60 * 1000, // 5 minutes
    placeholderData: (previousData) => previousData,
  });
};

export const useProduct = (id: number) => {
  return useQuery({
    queryKey: ['product', id],
    queryFn: () => productsApi.getProduct(id),
    enabled: !!id,
  });
};

export const useProductSearch = (query: string) => {
  return useQuery({
    queryKey: ['products', 'search', query],
    queryFn: () => productsApi.searchProducts(query),
    enabled: query.length >= 2,
    staleTime: 30 * 1000, // 30 seconds
  });
};

// Prefetch products for faster navigation
export const usePrefetchProducts = () => {
  const queryClient = useQueryClient();

  const prefetch = (categoryId: number) => {
    queryClient.prefetchQuery({
      queryKey: ['products', { categoryId }],
      queryFn: () => productsApi.listProducts({ category_id: categoryId }),
    });
  };

  return { prefetch };
};
```

```typescript
// src/features/pos/hooks/useCreateOrder.ts
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { salesApi } from '@/api/sales.api';
import { useCartStore } from '@/store/cartStore';
import { toast } from 'react-hot-toast';

export const useCreateOrder = () => {
  const queryClient = useQueryClient();
  const clearCart = useCartStore((state) => state.clearCart);

  return useMutation({
    mutationFn: salesApi.createOrder,
    onSuccess: (order) => {
      // Invalidate related queries
      queryClient.invalidateQueries({ queryKey: ['orders'] });
      queryClient.invalidateQueries({ queryKey: ['inventory'] });
      queryClient.invalidateQueries({ queryKey: ['reports'] });

      // Clear cart
      clearCart();

      // Show success message
      toast.success(`Order ${order.orderNo} created successfully!`);

      // Print receipt (optional)
      // printReceipt(order);
    },
    onError: (error: any) => {
      toast.error(error.response?.data?.error?.message || 'Failed to create order');
    },
  });
};
```

### 4. POS Page Component

```tsx
// src/features/pos/pages/POSPage.tsx
import { useState } from 'react';
import { useProducts } from '../hooks/useProducts';
import { useCategories } from '../hooks/useCategories';
import { useCartStore } from '@/store/cartStore';
import { useCreateOrder } from '../hooks/useCreateOrder';
import { ProductGrid } from '../components/ProductGrid';
import { Cart } from '../components/Cart';
import { PaymentModal } from '@/components/shared/PaymentModal';
import { CustomerSearch } from '@/components/shared/CustomerSearch';
import { CategoryTabs } from '../components/CategoryTabs';
import { SearchBar } from '@/components/ui/SearchBar';

export const POSPage = () => {
  const [selectedCategory, setSelectedCategory] = useState<number | null>(null);
  const [searchQuery, setSearchQuery] = useState('');
  const [isPaymentModalOpen, setPaymentModalOpen] = useState(false);

  // Data fetching
  const { data: categories } = useCategories();
  const { data: productsData, isLoading } = useProducts({
    category_id: selectedCategory,
    search: searchQuery,
    is_active: true,
  });

  // Cart state
  const { items, addItem, getGrandTotal } = useCartStore();

  // Create order mutation
  const createOrderMutation = useCreateOrder();

  const handleProductClick = (product: Product) => {
    if (product.variants?.length > 0) {
      // Show variant selection modal
      // For simplicity, just add the first variant
      addItem(product, product.variants[0]);
    } else {
      addItem(product);
    }
  };

  const handleCheckout = () => {
    if (items.length === 0) return;
    setPaymentModalOpen(true);
  };

  const handlePaymentComplete = (payments: Payment[]) => {
    const orderData = {
      order_type: useCartStore.getState().orderType,
      customer_id: useCartStore.getState().customerId,
      items: items.map((item) => ({
        product_id: item.productId,
        variant_id: item.variantId,
        qty: item.qty,
        unit_price: item.unitPrice,
        discount_amount: item.discountAmount,
        notes: item.notes,
      })),
      payments,
      notes: useCartStore.getState().notes,
    };

    createOrderMutation.mutate(orderData);
    setPaymentModalOpen(false);
  };

  return (
    <div className="flex h-screen bg-gray-100">
      {/* Left Panel - Products */}
      <div className="flex-1 flex flex-col">
        {/* Search & Categories */}
        <div className="p-4 bg-white border-b">
          <SearchBar
            value={searchQuery}
            onChange={setSearchQuery}
            placeholder="Search products by name or barcode..."
          />
          <CategoryTabs
            categories={categories || []}
            selected={selectedCategory}
            onChange={setSelectedCategory}
          />
        </div>

        {/* Product Grid */}
        <div className="flex-1 overflow-y-auto p-4">
          {isLoading ? (
            <div className="grid grid-cols-4 gap-4">
              {[...Array(8)].map((_, i) => (
                <div key={i} className="h-40 bg-gray-200 animate-pulse rounded-lg" />
              ))}
            </div>
          ) : (
            <ProductGrid
              products={productsData?.data || []}
              onProductClick={handleProductClick}
            />
          )}
        </div>
      </div>

      {/* Right Panel - Cart */}
      <div className="w-96 bg-white border-l flex flex-col">
        <div className="p-4 border-b">
          <CustomerSearch />
        </div>

        <div className="flex-1 overflow-y-auto">
          <Cart />
        </div>

        <div className="p-4 border-t space-y-4">
          <div className="flex justify-between text-lg font-semibold">
            <span>Total</span>
            <span>Rp {getGrandTotal().toLocaleString()}</span>
          </div>
          <button
            onClick={handleCheckout}
            disabled={items.length === 0 || createOrderMutation.isPending}
            className="w-full py-4 bg-blue-600 text-white rounded-lg font-semibold
                       hover:bg-blue-700 disabled:bg-gray-300 disabled:cursor-not-allowed
                       transition-colors"
          >
            {createOrderMutation.isPending ? 'Processing...' : 'Checkout'}
          </button>
        </div>
      </div>

      {/* Payment Modal */}
      <PaymentModal
        isOpen={isPaymentModalOpen}
        onClose={() => setPaymentModalOpen(false)}
        total={getGrandTotal()}
        onComplete={handlePaymentComplete}
      />
    </div>
  );
};
```

### 5. Product Grid Component

```tsx
// src/features/pos/components/ProductGrid.tsx
import { Product } from '@/types/product.types';
import { formatCurrency } from '@/lib/formatters';

interface ProductGridProps {
  products: Product[];
  onProductClick: (product: Product) => void;
}

export const ProductGrid = ({ products, onProductClick }: ProductGridProps) => {
  if (products.length === 0) {
    return (
      <div className="flex items-center justify-center h-64 text-gray-500">
        No products found
      </div>
    );
  }

  return (
    <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
      {products.map((product) => (
        <div
          key={product.id}
          onClick={() => onProductClick(product)}
          className="bg-white rounded-lg shadow-sm border border-gray-200 p-4 
                     cursor-pointer hover:shadow-md hover:border-blue-300 
                     transition-all duration-200"
        >
          {/* Product Image */}
          <div className="aspect-square mb-3 bg-gray-100 rounded-lg overflow-hidden">
            {product.images?.[0] ? (
              <img
                src={product.images[0].url}
                alt={product.name}
                className="w-full h-full object-cover"
                loading="lazy"
              />
            ) : (
              <div className="w-full h-full flex items-center justify-center text-gray-400">
                <span className="text-4xl">📦</span>
              </div>
            )}
          </div>

          {/* Product Info */}
          <h3 className="font-medium text-gray-900 truncate">{product.name}</h3>
          <p className="text-sm text-gray-500">{product.sku}</p>
          <p className="mt-2 text-lg font-semibold text-blue-600">
            {formatCurrency(product.basePrice)}
          </p>

          {/* Variant indicator */}
          {product.variants && product.variants.length > 0 && (
            <span className="inline-block mt-2 px-2 py-1 text-xs bg-gray-100 rounded">
              {product.variants.length} variants
            </span>
          )}
        </div>
      ))}
    </div>
  );
};
```

### 6. Cart Component

```tsx
// src/features/pos/components/Cart.tsx
import { Trash2, Plus, Minus } from 'lucide-react';
import { useCartStore } from '@/store/cartStore';
import { formatCurrency } from '@/lib/formatters';

export const Cart = () => {
  const { items, updateItemQty, removeItem, getSubtotal, getTaxTotal } =
    useCartStore();

  if (items.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center h-64 text-gray-500">
        <span className="text-4xl mb-2">🛒</span>
        <p>Cart is empty</p>
      </div>
    );
  }

  return (
    <div className="divide-y">
      {items.map((item) => (
        <div key={item.id} className="p-4">
          <div className="flex justify-between items-start mb-2">
            <div className="flex-1">
              <h4 className="font-medium text-gray-900">{item.name}</h4>
              <p className="text-sm text-gray-500">
                {formatCurrency(item.unitPrice)}
              </p>
            </div>
            <button
              onClick={() => removeItem(item.id)}
              className="text-red-500 hover:text-red-700 p-1"
            >
              <Trash2 size={18} />
            </button>
          </div>

          <div className="flex justify-between items-center">
            {/* Quantity controls */}
            <div className="flex items-center space-x-2">
              <button
                onClick={() => updateItemQty(item.id, item.qty - 1)}
                disabled={item.qty <= 1}
                className="p-1 rounded bg-gray-100 hover:bg-gray-200 
                           disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <Minus size={16} />
              </button>
              <span className="w-8 text-center font-medium">{item.qty}</span>
              <button
                onClick={() => updateItemQty(item.id, item.qty + 1)}
                className="p-1 rounded bg-gray-100 hover:bg-gray-200"
              >
                <Plus size={16} />
              </button>
            </div>

            {/* Line total */}
            <span className="font-semibold">
              {formatCurrency(item.qty * item.unitPrice - item.discountAmount)}
            </span>
          </div>

          {/* Discount display */}
          {item.discountAmount > 0 && (
            <p className="text-sm text-green-600 mt-1">
              Discount: -{formatCurrency(item.discountAmount)}
            </p>
          )}
        </div>
      ))}

      {/* Summary */}
      <div className="p-4 space-y-2 bg-gray-50">
        <div className="flex justify-between text-gray-600">
          <span>Subtotal</span>
          <span>{formatCurrency(getSubtotal())}</span>
        </div>
        <div className="flex justify-between text-gray-600">
          <span>Tax (11%)</span>
          <span>{formatCurrency(getTaxTotal())}</span>
        </div>
      </div>
    </div>
  );
};
```

## TypeScript Types

```typescript
// src/types/product.types.ts
export interface Product {
  id: number;
  sku: string;
  barcode: string | null;
  name: string;
  description: string | null;
  basePrice: number;
  costPrice: number;
  unit: string;
  category: Category | null;
  variants: ProductVariant[];
  images: ProductImage[];
  isActive: boolean;
  createdAt: string;
}

export interface ProductVariant {
  id: number;
  sku: string;
  variantName: string;
  priceAdjustment: number;
  isActive: boolean;
}

export interface ProductImage {
  id: number;
  url: string;
  isPrimary: boolean;
}

export interface Category {
  id: number;
  name: string;
  parentId: number | null;
  imageUrl: string | null;
}

export interface CartItem {
  id: string;
  productId: number;
  variantId: number | null;
  name: string;
  qty: number;
  unitPrice: number;
  discountAmount: number;
  notes: string;
}

export interface ProductFilter {
  search?: string;
  category_id?: number | null;
  is_active?: boolean;
  page?: number;
  per_page?: number;
}
```

## Utility Functions

```typescript
// src/lib/formatters.ts
export const formatCurrency = (
  amount: number,
  currency: string = 'IDR'
): string => {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency,
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(amount);
};

export const formatDate = (
  date: string | Date,
  format: 'short' | 'long' | 'datetime' = 'short'
): string => {
  const d = typeof date === 'string' ? new Date(date) : date;

  const options: Intl.DateTimeFormatOptions = {
    short: { day: '2-digit', month: '2-digit', year: 'numeric' },
    long: { day: 'numeric', month: 'long', year: 'numeric' },
    datetime: {
      day: '2-digit',
      month: '2-digit',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    },
  }[format];

  return d.toLocaleDateString('id-ID', options);
};

export const formatOrderNumber = (orderNo: string): string => {
  // JKT01-20260329-00001 -> #00001
  const parts = orderNo.split('-');
  return `#${parts[parts.length - 1]}`;
};
```

## Package.json

```json
{
  "name": "pos-frontend",
  "version": "1.0.0",
  "type": "module",
  "scripts": {
    "dev": "vite",
    "build": "tsc && vite build",
    "preview": "vite preview",
    "lint": "eslint src --ext ts,tsx",
    "lint:fix": "eslint src --ext ts,tsx --fix",
    "test": "vitest",
    "test:coverage": "vitest --coverage"
  },
  "dependencies": {
    "react": "^18.3.0",
    "react-dom": "^18.3.0",
    "react-router-dom": "^6.22.0",
    "@tanstack/react-query": "^5.28.0",
    "zustand": "^4.5.0",
    "axios": "^1.6.7",
    "react-hook-form": "^7.51.0",
    "@hookform/resolvers": "^3.3.4",
    "zod": "^3.22.4",
    "chart.js": "^4.4.2",
    "react-chartjs-2": "^5.2.0",
    "lucide-react": "^0.358.0",
    "react-hot-toast": "^2.4.1",
    "date-fns": "^3.4.0",
    "clsx": "^2.1.0",
    "tailwind-merge": "^2.2.0"
  },
  "devDependencies": {
    "@types/react": "^18.2.64",
    "@types/react-dom": "^18.2.21",
    "@vitejs/plugin-react": "^4.2.1",
    "typescript": "^5.4.2",
    "vite": "^5.1.6",
    "vite-plugin-pwa": "^0.19.0",
    "tailwindcss": "^3.4.1",
    "postcss": "^8.4.35",
    "autoprefixer": "^10.4.18",
    "eslint": "^8.57.0",
    "eslint-plugin-react-hooks": "^4.6.0",
    "@typescript-eslint/eslint-plugin": "^7.1.1",
    "@typescript-eslint/parser": "^7.1.1",
    "vitest": "^1.3.1",
    "@testing-library/react": "^14.2.1",
    "@testing-library/jest-dom": "^6.4.2"
  }
}
```

