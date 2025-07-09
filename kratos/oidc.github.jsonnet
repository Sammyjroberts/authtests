local claims = std.extVar('claims');

{
  identity: {
    traits: {
      [if 'email' in claims then 'email' else null]: claims.email,
      [if 'name' in claims then 'name.first' else null]: claims.name,
      [if 'login' in claims then 'username' else null]: claims.login,
      [if 'avatar_url' in claims then 'picture' else null]: claims.avatar_url,
    },
  },
}