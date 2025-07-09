local claims = {
  email_verified: false,
} + std.extVar('claims');

{
  identity: {
    traits: {
      [if 'email' in claims && claims.email_verified then 'email' else null]: claims.email,
      [if 'given_name' in claims then 'name.first' else null]: claims.given_name,
      [if 'family_name' in claims then 'name.last' else null]: claims.family_name,
      [if 'picture' in claims then 'picture' else null]: claims.picture,
    },
  },
}