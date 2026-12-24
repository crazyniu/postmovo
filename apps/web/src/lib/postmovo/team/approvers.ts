// PostMovo fork: who a post can be sent to for approval. Approvers and admins
// approve, as on the server, and nobody approves their own request.
interface Member {
	user_id: string;
	role: string;
	status: string;
}

export function approversFor<T extends Member>(
	members: readonly T[] | null | undefined,
	askingUserId: string | undefined
): T[] {
	return (members ?? []).filter(
		(member) =>
			member.status === 'active' &&
			(member.role === 'approver' || member.role === 'admin') &&
			member.user_id !== askingUserId
	);
}
