import { Dialog as SheetPrimitive } from "bits-ui";
import Root from "../sheet/sheet.svelte";
import Body from "./drawer-body.svelte";
import Content from "./drawer-content.svelte";
import Footer from "./drawer-footer.svelte";
import Header from "./drawer-header.svelte";

const Close = SheetPrimitive.Close;

export { Body, Close, Content, Footer, Header, Root };
