import axios from 'axios'

// In Docker, nginx proxies /api/* and /ws to the backend container,
// so we use relative URLs (empty string). In dev mode (localhost:3000),
// we use the full URL http://localhost:8080.
const BASE_URL = import.meta.env.VITE_API_URL !== undefined && import.meta.env.VITE_API_URL !== ''
  ? import.meta.env.VITE_API_URL
  : (import.meta.env.DEV ? 'http://localhost:8080' : '')

const api = axios.create({
  baseURL: BASE_URL,
  withCredentials: true,
  headers: { 'Content-Type': 'application/json' }
})

// Auth
export const register = (data) => api.post('/api/auth/register', data)
export const login = (data) => api.post('/api/auth/login', data)
export const logout = () => api.post('/api/auth/logout')

// Profile
export const getProfile = (id) => api.get('/api/profile', { params: id ? { id } : {} })
export const updateProfile = (data) => api.patch('/api/profile', data)

// Posts
export const createPost = (data) => api.post('/api/posts', data)
export const getMyPosts = () => api.get('/api/posts')
export const deletePost = (id) => api.delete('/api/posts', { params: { id } })
export const getFeed = () => api.get('/api/posts/feed')

// Groups
export const createGroup = (data) => api.post('/api/groups', data)
export const getAllGroups = () => api.get('/api/groups')
export const getGroupDetails = (id) => api.get('/api/groups/details', { params: { id } })
export const joinGroup = (id) => api.post('/api/groups/join', null, { params: { id } })
export const leaveGroup = (id) => api.post('/api/groups/leave', null, { params: { id } })

// Events
export const createEvent = (data) => api.post('/api/events', data)
export const getGroupEvents = (id) => api.get('/api/events', { params: { id } })
export const deleteEvent = (id) => api.delete('/api/events', { params: { id } })

// Messages
export const sendMessage = (data) => api.post('/api/messages', data)
export const getMessages = (withUserId) => api.get('/api/messages', { params: withUserId ? { with: withUserId } : {} })

// Notifications
export const getNotifications = () => api.get('/api/notifications')
export const markNotificationRead = (id) => api.post('/api/notifications/read', null, { params: { id } })
export const markAllNotificationsRead = () => api.post('/api/notifications/read-all')

// Followers
export const sendFollowRequest = (receiverId) => api.post('/api/follow', { receiver_id: receiverId })
export const respondToFollowRequest = (requestId, action) => api.post('/api/follow/respond', { request_id: requestId, action })
export const unfollowUser = (id) => api.delete('/api/unfollow', { params: { id } })
export const getFollowers = (id) => api.get('/api/followers', { params: id ? { id } : {} })
export const getFollowing = (id) => api.get('/api/following', { params: id ? { id } : {} })

// Comments
export const getComments = (postId) => api.get('/api/comments', { params: { post_id: postId } })
export const createComment = (data) => api.post('/api/comments', data)

// Event RSVP
export const rsvpEvent = (eventId, status) => api.post('/api/events/rsvp', { event_id: eventId, status })

// Group invitations & members
export const getGroupMembers = (id) => api.get('/api/groups/members', { params: { id } })
export const inviteToGroup = (data) => api.post('/api/groups/invite', data)
export const respondGroupInvite = (data) => api.post('/api/groups/invite/respond', data)

// Settings
export const changePassword = (data) => api.patch('/api/settings/password', data)
export const togglePrivacy = () => api.patch('/api/settings/privacy')
export const deactivateAccount = () => api.delete('/api/settings/deactivate')

export default api
