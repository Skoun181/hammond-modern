import NavBar from './nav-bar.vue'

describe('@components/nav-bar', () => {
  function linksFor(role) {
    const { vm } = shallowMount(
      NavBar,
      createComponentMocks({
        router: true,
        mocks: { $route: { name: 'home' } },
        store: {
          auth: {
            state: { currentUser: { name: 'My Name', role } },
            getters: { loggedIn: () => true },
          },
        },
      })
    )
    return vm.links.map(link => link.name)
  }

  it('consolidates integration and backup navigation into settings', () => {
    for (const role of ['ADMIN', 'USER']) {
      const links = linksFor(role)
      expect(links).toContain('settings')
      expect(links).not.toContain('site-settings')
      expect(links).not.toContain('backup')
      expect(links).not.toContain('home-assistant')
    }
  })

  it('shows user administration only to administrators', () => {
    expect(linksFor('ADMIN')).toContain('users')
    expect(linksFor('USER')).not.toContain('users')
  })
})
