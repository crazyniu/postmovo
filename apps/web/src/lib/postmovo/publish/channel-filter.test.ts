import { describe, expect, it } from 'vitest';
import { channelSelection, channelSelectionParams } from './channel-filter.ts';

const url = (query: string) => new URL(`https://app.example/publications${query}`);
const all = ['yt', 'ig', 'tt'];

describe('channel filter', () => {
	it('reads every channel, one channel page, a list or none from the URL', () => {
		expect(channelSelection(url(''))).toBeNull();
		expect(channelSelection(url('?channel=yt&channels=ig,tt'))).toEqual(['yt']);
		expect(channelSelection(url('?channels=ig,tt'))).toEqual(['ig', 'tt']);
		expect(channelSelection(url('?channels=none'))).toEqual([]);
	});

	it('writes every channel as no parameter and one channel as its page', () => {
		expect(channelSelectionParams(['tt', 'yt', 'ig'], all)).toEqual({ channel: '', channels: '' });
		expect(channelSelectionParams(['ig'], all)).toEqual({ channel: 'ig', channels: '' });
		expect(channelSelectionParams(['tt', 'yt'], all)).toEqual({ channel: '', channels: 'yt,tt' });
		expect(channelSelectionParams([], all)).toEqual({ channel: '', channels: 'none' });
	});

	it('forgets channels that are no longer connected', () => {
		expect(channelSelectionParams(['gone', 'ig'], all)).toEqual({ channel: 'ig', channels: '' });
	});
});
