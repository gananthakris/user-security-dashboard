import { useState, useEffect } from 'react'
import './App.css'

function App() {
    const [users, setUsers] = useState([])
    const [filter, setFilter] = useState('all')
    const [loading, setLoading] = useState(true)
    const [error, setError] = useState('')
    const [refreshKey, setRefreshKey] = useState(0)

    useEffect(() => {
        const controller = new AbortController()

        fetch('/api/users', { signal: controller.signal })
            .then(response => {
                if (!response.ok) {
                    throw new Error('Failed to fetch users')
                }
                return response.json()
            })
            .then(data => setUsers(data))
            .catch(error => {
                if (error.name !== 'AbortError') {
                    setError(error.message)
                }
            })
            .finally(() => {
                if (!controller.signal.aborted) {
                    setLoading(false)
                }
            })

        return () => controller.abort()
    }, [refreshKey])

    const refresh = () => {
        setLoading(true)
        setError('')
        setRefreshKey(previous => previous + 1)
    }

    const filteredUsers = users.filter(user => {
        if (filter === 'enabled') return user.mfa
        if (filter === 'disabled') return !user.mfa
        return true
    })

    const mfaDisabled = users.filter(user => !user.mfa).length
    const oldPasswords = users.filter(user => user.daysSinceChange > 365).length
    const inactiveUsers = users.filter(user => user.daysSinceAccess >= 90).length

    return (
        <main className="dashboard">
            <header className="dashboard-header">
                <div>
                    <h1>User Security Dashboard</h1>
                    <p>Monitor account security and activity.</p>
                </div>

                <button onClick={refresh} disabled={loading}>
                    {loading ? 'Loading...' : 'Refresh'}
                </button>
            </header>

            {error && (
                <div className="error" role="alert">
                    {error}. Please verify the Go server is running.
                </div>
            )}

            <section className="summary">
                <div className="summary-card">
                    <span>Total Users</span>
                    <h2>{users.length}</h2>
                </div>

                <div className="summary-card">
                    <span>MFA Disabled</span>
                    <h2 className="danger">{mfaDisabled}</h2>
                </div>

                <div className="summary-card">
                    <span>Passwords Over 365 Days</span>
                    <h2 className="danger">{oldPasswords}</h2>
                </div>

                <div className="summary-card">
                    <span>Inactive 90+ Days</span>
                    <h2 className="danger">{inactiveUsers}</h2>
                </div>
            </section>

            <section className="table-panel">
                <div className="table-header">
                    <div>
                        <h2>User Accounts</h2>
                        <p>
                            Showing {filteredUsers.length} of {users.length} users
                        </p>
                    </div>

                    <label>
                        MFA Status
                        <select
                            value={filter}
                            onChange={event => setFilter(event.target.value)}
                        >
                            <option value="all">All Users</option>
                            <option value="enabled">MFA Enabled</option>
                            <option value="disabled">MFA Disabled</option>
                        </select>
                    </label>
                </div>

                {loading && <p role="status">Loading user accounts...</p>}

                {!loading && (
                    <div className="table-wrapper">
                        <table>
                            <thead>
                                <tr>
                                    <th>Human User</th>
                                    <th>Create Date</th>
                                    <th>Password Changed Date</th>
                                    <th>Days Since Change</th>
                                    <th>Last Access Date</th>
                                    <th>Days Since Access</th>
                                    <th>MFA</th>
                                </tr>
                            </thead>

                            <tbody>
                                {filteredUsers.map(user => (
                                    <tr key={user.name}>
                                        <td>{user.name}</td>
                                        <td>{user.createDate}</td>
                                        <td>{user.passwordChangedDate}</td>

                                        <td className={user.daysSinceChange > 30 ? 'danger' : ''}>
                                            {user.daysSinceChange}
                                        </td>

                                        <td>{user.lastAccessDate}</td>

                                        <td className={user.daysSinceAccess >= 30 ? 'danger' : ''}>
                                            {user.daysSinceAccess}
                                        </td>

                                        <td>
                                            <span className={user.mfa ? 'badge enabled' : 'badge disabled'}>
                                                {user.mfa ? 'Yes' : 'No'}
                                            </span>
                                        </td>
                                    </tr>
                                ))}

                                {filteredUsers.length === 0 && (
                                    <tr>
                                        <td colSpan="7">No users found.</td>
                                    </tr>
                                )}
                            </tbody>
                        </table>
                    </div>
                )}
            </section>
        </main>
    )
}

export default App