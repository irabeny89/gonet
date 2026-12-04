# Gonet

<!--toc:start-->

- [Gonet](#gonet)
  - [Features](#features)
  - [Conventional Commits & Releases](#conventional-commits-releases)

<!--toc:end-->

## Featured Wrappers

- Passwordless session auth handlers (code, login, session and logout)
- Hashing and verification using Argon.
- Data encryption.
- Optimized http server.
- HTTP middlewares for auth, rate limiting and middleware composability.
- SMTP email.
- Helper functions.

## Conventional Commits & Releases

Using [cocogitto](https://github.com/cocogitto/cocogitto) for better experience.

Run these commands:

```sh
# cog help
cog -h

# generate cog cli completions
cog generate-completions

# create cog.toml file
cog init

# commit changes
cog commit

# bump version & set tag
cog bump -a
```

Based on the [cog.toml](cog.toml) file and/or `cog install-hook -a` command,
commit messages are mandatory conventional.

> Use `cog bump -a` to bump version, set tag and push to remote repository.
