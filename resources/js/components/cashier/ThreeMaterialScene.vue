<script setup lang="ts">
import * as THREE from 'three';
import { onBeforeUnmount, onMounted, ref } from 'vue';

const containerRef = ref<HTMLDivElement | null>(null);
const webglReady = ref(true);

let animationFrameId: number | null = null;
let resizeObserver: ResizeObserver | null = null;
let renderer: THREE.WebGLRenderer | null = null;
let cleanupListeners: (() => void) | null = null;

onMounted(() => {
    const container = containerRef.value;
    if (!container) {
        return;
    }

    try {
        const width = container.clientWidth || 480;
        const height = container.clientHeight || 220;

        const scene = new THREE.Scene();
        const camera = new THREE.PerspectiveCamera(45, width / height, 0.1, 1000);
        camera.position.z = 6;
        camera.position.y = 0.8;

        renderer = new THREE.WebGLRenderer({ alpha: true, antialias: true });
        renderer.setSize(width, height);
        renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
        renderer.shadowMap.enabled = true;
        renderer.shadowMap.type = THREE.PCFSoftShadowMap;
        container.appendChild(renderer.domElement);

        const ambientLight = new THREE.AmbientLight(0xffffff, 0.65);
        scene.add(ambientLight);

        const dirLight = new THREE.DirectionalLight(0xffffff, 0.85);
        dirLight.position.set(5, 10, 7);
        dirLight.castShadow = true;
        scene.add(dirLight);

        const fillLight = new THREE.DirectionalLight(0xe0e7ff, 0.35);
        fillLight.position.set(-5, 0, -5);
        scene.add(fillLight);

        const floatingGroup = new THREE.Group();
        scene.add(floatingGroup);

        const brickMat = new THREE.MeshStandardMaterial({ color: '#f97316', roughness: 0.7, metalness: 0.1 });
        const pipeMat = new THREE.MeshStandardMaterial({ color: '#3b82f6', roughness: 0.4, metalness: 0.2 });
        const hatMat = new THREE.MeshStandardMaterial({ color: '#eab308', roughness: 0.5, metalness: 0.1 });

        const brickGeo = new THREE.BoxGeometry(1.2, 0.6, 0.6);
        const brick = new THREE.Mesh(brickGeo, brickMat);
        brick.position.set(-1.5, 0, 0);
        brick.rotation.set(0.5, 0.5, 0);
        brick.castShadow = true;
        floatingGroup.add(brick);

        const pipeGeo = new THREE.CylinderGeometry(0.3, 0.3, 1.5, 32);
        const pipe = new THREE.Mesh(pipeGeo, pipeMat);
        pipe.position.set(1.2, 0.5, -0.5);
        pipe.rotation.set(Math.PI / 4, 0, Math.PI / 4);
        pipe.castShadow = true;
        floatingGroup.add(pipe);

        const hatGroup = new THREE.Group();
        const domeGeo = new THREE.SphereGeometry(0.5, 32, 16, 0, Math.PI * 2, 0, Math.PI / 2);
        const dome = new THREE.Mesh(domeGeo, hatMat);
        const brimGeo = new THREE.CylinderGeometry(0.65, 0.65, 0.05, 32);
        const brim = new THREE.Mesh(brimGeo, hatMat);
        hatGroup.add(dome);
        hatGroup.add(brim);
        hatGroup.position.set(0, -0.75, 1);
        hatGroup.rotation.set(-0.2, 0.5, 0.1);
        floatingGroup.add(hatGroup);

        let mouseX = 0;
        let mouseY = 0;

        const onMouseMove = (event: MouseEvent) => {
            const rect = container.getBoundingClientRect();
            mouseX = event.clientX - rect.left - rect.width / 2;
            mouseY = event.clientY - rect.top - rect.height / 2;
        };

        container.addEventListener('mousemove', onMouseMove);

        const updateSize = () => {
            if (!renderer || !container) {
                return;
            }
            const w = container.clientWidth;
            const h = container.clientHeight;
            if (w <= 0 || h <= 0) {
                return;
            }
            camera.aspect = w / h;
            camera.updateProjectionMatrix();
            renderer.setSize(w, h);
        };

        resizeObserver = new ResizeObserver(updateSize);
        resizeObserver.observe(container);

        const clock = new THREE.Clock();
        const animate = () => {
            animationFrameId = requestAnimationFrame(animate);
            const t = clock.getElapsedTime();

            brick.position.y = Math.sin(t * 1.5) * 0.1;
            pipe.position.y = 0.5 + Math.cos(t * 1.2) * 0.1;
            hatGroup.position.y = -0.75 + Math.sin(t * 2) * 0.05;

            brick.rotation.x += 0.004;
            brick.rotation.y += 0.008;
            pipe.rotation.x += 0.008;
            pipe.rotation.z += 0.004;

            const targetY = mouseX * 0.0012;
            const targetX = mouseY * 0.0012;
            floatingGroup.rotation.y += (targetY - floatingGroup.rotation.y) * 0.05;
            floatingGroup.rotation.x += (targetX - floatingGroup.rotation.x) * 0.05;

            renderer?.render(scene, camera);
        };
        animate();

        cleanupListeners = () => {
            container.removeEventListener('mousemove', onMouseMove);
            brickGeo.dispose();
            pipeGeo.dispose();
            domeGeo.dispose();
            brimGeo.dispose();
            brickMat.dispose();
            pipeMat.dispose();
            hatMat.dispose();
        };
    } catch {
        webglReady.value = false;
    }
});

onBeforeUnmount(() => {
    if (animationFrameId !== null) {
        cancelAnimationFrame(animationFrameId);
    }
    if (resizeObserver) {
        resizeObserver.disconnect();
    }
    if (cleanupListeners) {
        cleanupListeners();
    }
    if (renderer) {
        renderer.dispose();
        if (renderer.domElement.parentNode) {
            renderer.domElement.parentNode.removeChild(renderer.domElement);
        }
    }
});
</script>

<template>
    <div
        class="bg-gradient-to-br from-zinc-100 to-zinc-200 rounded-3xl shadow-inner border border-zinc-200 relative overflow-hidden min-h-[240px] group"
    >
        <div class="absolute top-4 left-4 z-10 pointer-events-none">
            <span
                class="bg-white/85 backdrop-blur text-xs font-semibold px-3 py-1.5 rounded-full border border-zinc-200 text-zinc-600 shadow-sm inline-flex items-center gap-1.5"
            >
                <i class="ph-fill ph-cube text-brand-orange"></i>
                Interactive 3D Material
            </span>
        </div>

        <div v-if="webglReady" ref="containerRef" class="absolute inset-0 cursor-move"></div>
        <div v-else class="absolute inset-0 flex items-center justify-center text-zinc-400 text-xs">
            Preview 3D tidak tersedia
        </div>

        <div
            class="absolute bottom-4 right-4 z-10 opacity-60 group-hover:opacity-100 transition-opacity pointer-events-none"
        >
            <p class="text-[11px] text-zinc-500 font-medium">Arahkan kursor untuk memutar sudut pandang</p>
        </div>
    </div>
</template>
