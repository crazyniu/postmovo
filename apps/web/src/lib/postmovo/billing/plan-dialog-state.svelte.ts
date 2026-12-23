// PostMovo fork: Buffer's "Change your plan" dialog opens from anywhere a
// limit shows: the usage card, the account menu, a locked network or channel.
let open = $state(false);

export const planDialog = {
  get open() {
    return open;
  },
  set open(value: boolean) {
    open = value;
  },
  show() {
    open = true;
  },
};
