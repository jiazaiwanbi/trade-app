import { Navigate, Route, Routes } from 'react-router-dom'
import { AppLayout } from './components/AppLayout'
import { ProtectedRoute } from './components/ProtectedRoute'
import { AdminRoute } from './components/AdminRoute'
import { LoginPage } from './pages/LoginPage'
import { RegisterPage } from './pages/RegisterPage'
import { ListingsPage } from './pages/ListingsPage'
import { ListingDetailPage } from './pages/ListingDetailPage'
import { CreateListingPage } from './pages/CreateListingPage'
import { MyListingsPage } from './pages/MyListingsPage'
import { MyOrdersPage } from './pages/MyOrdersPage'
import { MyDisputesPage } from './pages/MyDisputesPage'
import { DisputeDetailPage } from './pages/DisputeDetailPage'
import { AdminUsersPage } from './pages/AdminUsersPage'
import { AdminListingsPage } from './pages/AdminListingsPage'
import { AdminDisputesPage } from './pages/AdminDisputesPage'

export default function App() {
  return (
    <Routes>
      <Route element={<AppLayout />}>
        <Route path="/" element={<Navigate to="/listings" replace />} />
        <Route path="/register" element={<RegisterPage />} />
        <Route path="/login" element={<LoginPage />} />
        <Route path="/listings" element={<ListingsPage />} />
        <Route path="/listings/:id" element={<ListingDetailPage />} />
        <Route path="/sell" element={<ProtectedRoute><CreateListingPage /></ProtectedRoute>} />
        <Route path="/my-listings" element={<ProtectedRoute><MyListingsPage /></ProtectedRoute>} />
        <Route path="/my-orders" element={<ProtectedRoute><MyOrdersPage /></ProtectedRoute>} />
        <Route path="/my-disputes" element={<ProtectedRoute><MyDisputesPage /></ProtectedRoute>} />
        <Route path="/disputes/:id" element={<ProtectedRoute><DisputeDetailPage /></ProtectedRoute>} />
        <Route path="/admin/users" element={<AdminRoute><AdminUsersPage /></AdminRoute>} />
        <Route path="/admin/listings" element={<AdminRoute><AdminListingsPage /></AdminRoute>} />
        <Route path="/admin/disputes" element={<AdminRoute><AdminDisputesPage /></AdminRoute>} />
      </Route>
    </Routes>
  )
}
