import axios from './axiosFun';

export function getFriends(search = '') {
  return axios.get('/api/friends', { params: { search } }).then(res => res.data.data || []);
}

export function addFriendApi(username) {
  return axios.post('/api/friends', { username });
}

export function deleteFriendApi(id) {
  return axios.delete(`/api/friends/${id}`);
}

export function getFriendDetail(id) {
  return axios.get(`/api/friends/${id}`).then(res => res.data.data || {});
}
