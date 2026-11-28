export function messageFor(errorCode: string | null): string {
  switch (errorCode) {
    case 'invalid_name':
      return 'Enter your name.'
    case 'invalid_username':
      return 'Usernames are 3 to 32 characters.'
    case 'invalid_password':
      return 'Passwords are 8 to 72 characters.'
    case 'username_already_taken':
      return 'That username is taken.'
    case 'invalid_credentials':
      return 'Wrong username or password.'
    case 'invalid_content':
      return 'Posts are 1 to 1000 characters.'
    case 'invalid_tag':
      return 'Up to 10 tags, each up to 32 characters.'
    case 'invalid_parent_comment_id':
      return 'The comment you are replying to is no longer available.'
    default:
      return 'Something went wrong. Please try again.'
  }
}
